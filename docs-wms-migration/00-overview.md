# WMS — System Reference for Go + Postgres + Next.js/AntD Migration

> **Purpose of this document set.** It captures the *current* WMS implementation (`apps/wms-service` + `apps/wms-web`) as the source of truth for a re-platform to **Go + PostgreSQL** on the backend, with the frontend staying on **Next.js + Ant Design**. It is a reference, not the migration plan — the plan will be built from it later.

## Document set

| File | Contents |
|------|----------|
| `00-overview.md` | Architecture, tech stack, multi-tenancy model, cross-cutting concerns, migration implications (this file). |
| `02-database.md` | Every MongoDB collection: fields, types, enums, indexes, relationships. The data model to port to Postgres. |
| `03-api-contract.md` | Every HTTP endpoint (web + mobile): method, path, permission, request/response. The contract the Go service must preserve. |
| `04-pages.md` | Every Next.js page/route: purpose, AntD UI, and which backend endpoints it calls. The frontend surface that must keep working. |

---

## 1. Current tech stack

### Backend — `apps/wms-service`
- **NestJS 10** on **Fastify** (`@nestjs/platform-fastify`).
- **MongoDB** via **Mongoose 8** (`@nestjs/mongoose`), with a custom **tenancy-mongoose** layer for multi-tenant connection/DB scoping.
- **Redis** (`ioredis`) — caching + throttling (`nestjs-throttler-storage-redis`).
- **RabbitMQ-style broker** (`wareflex-broker`) — async messaging/event consumers between services (OMS, IAM, Platform, WMS internal).
- **AWS S3** (`@aws-sdk/client-s3` + presigned POST) — attachments/uploads.
- **Swagger** (`@nestjs/swagger`) — API docs.
- **@nestjs/schedule** — cron jobs.
- Auth: JWT (`jsonwebtoken`) validated via a `PartnerAuth`/permission guard layer; permissions are `EWMSPermissionCode` codes.
- Shared workspace packages: `wms-models` (domain types/enums — **the schema source of truth**), `base-backend`, `base-models`, `wareflex-utils`, `wareflex-broker`, plus `iam-models`, `oms-models`, `common-models`, `activity-models`.

### Frontend — `apps/wms-web`
- **Next.js 14** (app router, `app/[locale]/...`), React 18.
- **Ant Design 5** (`antd`, `@ant-design/cssinjs`, `@ant-design/nextjs-registry`) + Tailwind for layout utilities.
- **TanStack React Query v4** for server state; **axios** `httpClient` for transport.
- **next-intl** for i18n (`[locale]` segment, `locales/`).
- **Mapbox / react-map-gl / turf** for warehouse location maps.
- Printing: `react-to-print`, `react-barcode`, QR/RFID labels. Excel via `xlsx`.
- Shares the same `wms-models` types as the backend.

> **Migration implication:** the frontend is *already* on the target stack (Next.js + AntD). The re-platform is overwhelmingly a **backend** effort (NestJS/Mongo → Go/Postgres). The frontend mainly needs its API client repointed and any contract drift reconciled — see `03-api-contract.md` and the API-client section of `04-pages.md`.

---

## 2. Multi-tenancy model (critical for the Postgres design)

- The service is **multi-tenant**. Tenant = an **IAM "Project"** (a warehouse context), carried on every request as the **`X-TENANT-ID`** header.
- The frontend sets `X-TENANT-ID` from `localStorage.project.id` (the user's selected project/warehouse). The raw JWT is sent in `Authorization` **without** a `Bearer` prefix. `locale` and `timezone` headers are also injected. There is **no response interceptor / central 401 handling** today.
- On the backend, **tenancy-mongoose** isolates each tenant (per-tenant DB/connection). Almost every collection also carries an explicit `tenantId` field. A few endpoints opt out via `@IsCheckTenant(false)` (e.g. `/warehouses/all`).
- **Not all "entities" are WMS-owned.** Several are *projected on demand from other services over the broker*, with **no WMS collection**:
  - **Warehouse** = an IAM **Project** (≈ `tenantId`). There is no `warehouses` collection — model it as the **tenant discriminator**, not a table.
  - **User**, **Role**, **Company** are read from **IAM / Platform** over the broker (WMS holds only `UserSettings` and projected role/permission data).
  - **Products** are **synced from OMS** and largely **read-only** in WMS.

> **Migration implication:** In Postgres, model tenancy as a **`tenant_id` column on every table** (single shared schema) or **schema-per-tenant**, but do **not** create tables for Warehouse/User/Role/Company as first-class WMS-owned data — preserve the "projected from IAM/OMS/Platform" boundary (via API calls or a sync/materialization strategy).

---

## 3. Backend module map (45 modules)

**Domain (own collections + HTTP API):**
- *Inbound:* `inbound.order`, `receipt.note`, `receipt.issue`, `put.away`, `checking`
- *Outbound:* `outbound.order`, `batch.order`, `picklist`, `packing`, `delivery.note`
- *Inventory & stock:* `inventory`, `inventory.trans`, `inventory.period`, `adjust.request`, `transfer.request`, `unit.load`, `point`, `storage`
- *Master data & warehouse:* `product`, `product.group`, `warehouse`, `warehouse.zone`, `warehouse.location`, `partner`, `label`, `counter`
- *Admin / config / cross-cutting:* `user`, `user.setting`, `role`, `company`, `configuration`, `custom.field`, `custom.field.mapping`, `metadata`, `dashboard`, `report`, `aggregation`, `upload`

**Integration / infrastructure (broker consumers, jobs — usually no HTTP API):**
- `consumer.oms`, `consumer.wms`, `consumer.iam`, `consumer.platform`, `consumer.message`, `cron.job`, `migration`

See `02-database.md` for the data each owns, `03-api-contract.md` for endpoints, and the *Integration / Event Consumers* section of `02-database.md` for broker topics.

---

## 4. Cross-cutting backend conventions

- **Response envelope:** every endpoint returns `IResponse<T>` (`{ data, message, ... }`, helper `resOk(...)`). Lists use `PaginateResponse<T>`.
- **Web vs Mobile controllers:** many modules ship a `controller.ts` (web) **and** a `mobile.controller.ts` with overlapping-but-distinct endpoints. The Go service must preserve both surfaces.
- **Permissions:** handlers are gated with `@Permissions([EWMSPermissionCode...])`; `@Permissions([])` = authenticated-only. A few handlers (e.g. some `unit.load`) have no gate — noted in the API doc.
- **Code generation:** `Counter` is an internal sequence generator (no `tenantId`, no API) used to mint document numbers (`no` fields). Most documents have a unique `{ no: 1 }` index — **`BatchOrders` notably does not**.
- **Soft delete & audit:** `BaseDocument` provides `_id`, `createdAt`, `updatedAt`, and (on many) `deletedAt`, `active`, `createdBy`. Port these to standard Postgres columns.
- **Dynamic fields:** `custom.field` (definitions) → `custom.field.mapping` (per-entity bindings, with a denormalized field embed and `isHead`/`next` linked-list ordering) → `metadata` (reference lists) → `configuration` (operation rule flags). This trio drives per-tenant dynamic fields and operation rules; design it deliberately in Postgres (JSONB vs. EAV) — see `02-database.md`.

---

## 5. Migration implications cheat-sheet

| Area | Mongo today | Postgres / Go consideration |
|------|-------------|-----------------------------|
| Tenancy | per-tenant DB/connection + `tenantId` field | `tenant_id` column everywhere (or schema-per-tenant); enforce in every query |
| Embedded sub-docs (items, locations, addresses, label) | nested arrays/objects | child tables **or** JSONB; line-items almost certainly child tables for query/joins |
| Enums | TS string enums in `wms-models` | Postgres enums or `text` + check constraints; keep values identical for API compatibility |
| Doc numbers (`no`) | `Counter` collection sequence | Postgres sequence per (tenant, entity) or dedicated counter table |
| Warehouse / User / Role / Company | projected from IAM/OMS/Platform over broker | keep as external; call services or sync — do not own as WMS tables |
| Inventory ledger | `Inventory` (balances) + `InventoryTrans` (movements) | transactional tables; replicate sign/mutation rules exactly (see inventory section) |
| Async events | `wareflex-broker` consumers | preserve topic contracts; choose Go broker client |
| Attachments | S3 presigned | unchanged (S3) |
| Dynamic custom fields | custom.field + mapping + metadata + configuration | JSONB or EAV; preserve linked-list ordering semantics |
