# WMS Migration Plan — Go + Postgres + Next.js/Connect-RPC

> **Goal:** Re-platform WMS (`apps/wms-service` NestJS/Mongo + `apps/wms-web` Next.js/axios) into this monorepo as **`apps/wms-service`** (Go + Postgres, Bazel) and **`apps/wms-web`** (Next.js + AntD + Connect-RPC), **mirroring the `iam-service` / `iam-web` structure exactly**.
>
> Source of truth for *what* to build: [`00-overview.md`](./00-overview.md), [`02-database.md`](./02-database.md), [`03-api-contract.md`](./03-api-contract.md), [`04-pages.md`](./04-pages.md).
> Source of truth for *how* to build it: the `iam-service` / `iam-web` layering described below and `CLAUDE.md` + `.claude/rules/*`.

---

## 1. Architectural translation (WMS concept → this monorepo)

| WMS (NestJS/Mongo) | This monorepo (Go/Postgres) | Notes |
|---|---|---|
| NestJS module (`src/libs/modules/X`) | Go module `apps/wms-service/internal/modules/X` | Same `domain/ · usecase/ · repository/ · transport/` layering as iam-service. |
| Mongoose schema (`schema.ts`) | Postgres table(s) + `sql/schema.sql` + `repository/queries/*.sql` (sqlc) | Embedded arrays → child tables (line items) or JSONB (snapshots/config). |
| HTTP REST controller (`controller.ts`) | Connect-RPC service in `proto/wms/v1/*.proto` + `transport/api.go` | One proto `service` per module; one `rpc` per endpoint. |
| `mobile.controller.ts` | Same proto service, separate `rpc`s (e.g. `MobileListReceiptNotes`) | Preserve both surfaces; do not invent a second transport. |
| `IResponse<T>` / `PaginateResponse<T>` | Connect response message; lists return `repeated` + a `shared.v1.Pagination` | Mirror iam-web list responses. |
| `@Permissions([EWMSPermissionCode.X])` | Auth interceptor + per-RPC permission metadata | Reuse iam-service's `cmd/api/auth.go` `procedureRules` pattern. |
| `X-TENANT-ID` header + tenancy-mongoose | `tenant_id` column on **every** table + tenant extracted in interceptor → context | Single shared schema, tenant-scoped queries (NOT schema-per-tenant). |
| `Counter` collection | Postgres counter table keyed `(tenant_id, name)` or sequence | Mint `no` codes; see §4.3. |
| `wareflex-broker` consumers / events | Kafka consumers + transactional **outbox** (iam-service pattern) | `transport/consumer.go`; emit via `outbox.Insert` inside the write tx. |
| `@nestjs/schedule` cron | Go cron (see iam-service if present) or k8s CronJob calling an RPC | Redis lock for fan-out concurrency. |
| S3 presigned (`storage`, `upload`) | Unchanged (S3); stateless RPC returning presigned POST | No table. |
| axios `httpClient` + AntD (wms-web) | `@connectrpc/connect-query` + generated stubs + AntD 5 | Drop axios entirely; follow iam-web `_logic/_ui` split. |

**Entities NOT owned by WMS** (projected from IAM/OMS/Platform over the broker): **Warehouse, User, Role, Company**. Do **not** create tables for these. Reach them via cross-service gRPC/Connect calls (to `iam-service`) or a sync/materialization strategy — preserve the boundary. **Warehouse = IAM Project = `tenant_id`**, not a table.

---

## 2. Target service layout (mirror iam-service)

```
apps/wms-service/
├── cmd/
│   ├── api/                 # main.go (wiring) + auth.go (procedureRules / permission map)
│   └── refdata/             # seed metadata/default config catalogs (if needed)
├── internal/
│   ├── config/              # Config + Load() from env
│   ├── constants/           # permission codes, kafka topics, enums
│   ├── middlewares/         # tenant-extraction interceptor, RPC logger, rate limiter, audit
│   └── modules/             # one dir per WMS module (see §5)
├── sql/
│   ├── migration/           # goose 001_..., expand-contract
│   ├── seed/                # dev seed (one tenant, sample products/zones)
│   └── schema.sql           # full schema dump (sqlc reads this)
├── sqlc.yaml                # one codegen block per module (copy iam-service block)
└── .env.enc / .env
```

Each module follows the iam-service template **exactly**:

```
internal/modules/<module>/
├── domain/      <module>.go (aggregate + New()) · repository.go (iface, //go:generate mockgen)
│               · usecase.go (CommandPort/QueryPort ifaces) · dto.go · event.go (if emits) · mock/
├── usecase/     abtraction.go (NewCommand/NewQuery) · <operation>.go per cmd/query
│               · mapper.go · *_test.go · integration_test.go
├── repository/  postgres.go (impl + RowToDomain) · queries/<table>.sql · db/ (sqlc gen) · mock/
└── transport/   api.go (Connect handler: proto ↔ domain DTO)
```

**Conventions to carry over verbatim** (from iam-service + memory/rules):
- Write paths use `transaction.WithTx`; reads call `db.Querier` directly via `getDB(ctx)` (tx-aware). Route reads through usecase only when logic is non-trivial.
- Repos return **value** domain types via `RowToDomain`; mapping funcs use value in/out, never pointers.
- Optimistic concurrency: `version` column + CAS `Update` query + `RetryUpdate` loop.
- Soft delete: `deleted_at`, `active`; audit: `created_by_id`/`updated_by_id` extracted from ctx (`cserver.UserIDFromCtx`) **inside the usecase**, never passed from transport.
- sqlc for all DB access; dynamic list filters via `-- :if @param`; `Count*` mirrors `List*` filters.
- Use `idutil.Uuidv7()` for new ids (WMS used app-generated UUIDs, not ObjectIds — compatible).
- Idempotency keys (e.g. `InventoryTrans.transactionId`) → **unique constraint**; swallow unique-violation as the Nest code does.

---

## 3. Proto contracts (`proto/wms/v1/`)

- New domain dir `proto/wms/v1/` (never touch `iam/v1`). Versioned; breaking changes → `v2/`.
- One `.proto` per module, e.g. `product.proto`, `inbound_order.proto`, `receipt_note.proto`, `inventory.proto`, `outbound_order.proto`, `picklist.proto`, `metadata.proto`, `custom_field.proto`, etc.
- Reuse `shared/v1/pagination.proto` for `PaginateResponse`. Define shared WMS messages (`Metadata`, `Attachment`, `Dimension`, `RefEntity`, `RefPartner`, `ProductMeasure`) once in `proto/wms/v1/common.proto`.
- Enums map 1:1 to WMS TS enums **keeping string values identical** for API/data compatibility (e.g. `E_WMSStatusInbound`, `EInventoryTransType`).
- After any `.proto` edit: **`just proto`** → regenerates Go (`libs/gobuf/wms/v1/`) and TS (`libs/ts/api-client/src/gen/wms/v1/`), both committed. Add `WmsXxxQuery` namespace exports to `libs/ts/api-client/src/index.ts`.
- Mobile endpoints become additional RPCs on the same service (prefix `Mobile`), preserving the dual surface.

---

## 4. Database design (Postgres)

General rules (apply to every table): `id text PK` (uuidv7), `tenant_id text NOT NULL`, `created_at/updated_at`, `created_by_id/updated_by_id`, `active bool`, `deleted_at`, `version int`. Composite indexes lead with `tenant_id`. Unique business codes become `UNIQUE (tenant_id, no)` (except `BatchOrders`, which has no unique `no` — preserve that).

### 4.1 Embedded sub-docs → tables vs JSONB
- **Line items** (`items[]` on orders/notes/picklists/packings) → **child tables** (`<parent>_items`) for query/join/aggregation. FK `(tenant_id, parent_id)`.
- **Snapshots / refs** (`createdBy`, `customer` RefPartner, `uom`/`packageHU` Metadata, `attachments[]`, `dimension`, `measure`) → **JSONB** columns (denormalized snapshots, not live FKs) — matches Mongo embed semantics.
- **Config blobs** (`Configuration.inbound/outbound/process`, `CustomField.extraData`) → **JSONB**.
- **Geo** (`Point.location`) → PostGIS `geography(Point)` + GiST index (replaces Mongo `2dsphere`).

### 4.2 Inventory ledger (replicate sign/mutation rules exactly — see 02-database §Inventory)
- `inventories` (balance master, `quantity ≥ 0` enforced), `inventory_trans` (immutable ledger, signed deltas), `inventory_period` (daily snapshot upsert).
- `inventory_trans.transaction_id` → **`UNIQUE (tenant_id, transaction_id)`**; insert conflict swallowed (idempotency).
- Sign rules (`PICK/*_OUT` negative; others positive), `allowCreateInventory` (only `INBOUND_IN` creates), `allowIncreaseInventory` (only `OUTBOUND_OUT/ADJUST_IN/ADJUST_OUT` `$inc`) live in the **inventory usecase**, all inside one `transaction.WithTx`.

### 4.3 Doc-number counters
- Table `counters (tenant_id, name, prefix, format, starting_counter, current_counter, current_date, PRIMARY KEY (tenant_id, name))`; `next(tenant_id, name)` increments atomically (`UPDATE ... RETURNING` inside the write tx, with per-day reset on `current_date`). No RPC; internal repo only.

### 4.4 Migration order (goose, expand-contract)
Numbered to respect FK dependencies: extensions → counters/metadata → partners/products/product_groups → zones/locations → inventory/inventory_trans/inventory_period → inbound (orders→receipts→issues→putaway→checking) → outbound (orders→batch→picklist→packing→delivery) → stock (adjust/transfer/unit_load/point) → admin (user_settings/custom_fields/custom_field_mappings/configurations/migrations).

---

## 5. Module inventory & build order (45 modules)

Group → modules. Build in dependency order; each module is one full vertical slice (domain→repo→usecase→transport→proto→wiring→tests).

**Phase 0 — Foundations (no business endpoints)**
`config`, `constants` (permission codes from §03 enum list), tenant-extraction interceptor, `counter` (internal), `metadata`, `configuration`, `custom.field`, `custom.field.mapping`, `migration` (bookkeeping). These bootstrap a tenant (the IAM `PROJECT_CREATED` consumer creates default metadata/zones/config — see §6).

**Phase 1 — Master data & warehouse**
`product` (read/sync only, no create API), `product.group`, `partner`, `label`, `warehouse.zone` (auto-generates child locations), `warehouse.location`, `point`, `storage` (no table), `warehouse` (no table — IAM project projection).

**Phase 2 — Inventory & stock control**
`inventory` (calc/recommend RPCs), `inventory.trans` (no RPC), `inventory.period` (no RPC, cron), `adjust.request`, `transfer.request`, `unit.load`.

**Phase 3 — Inbound**
`inbound.order`, `receipt.note`, `receipt.issue`, `put.away`, `checking` (incl. public/unauth create RPC).

**Phase 4 — Outbound**
`outbound.order`, `batch.order` (note: no unique `no`), `picklist`, `packing`, `delivery.note`.

**Phase 5 — Admin / reporting / cross-cutting**
`user.setting` (only WMS-owned user data), `report` (on-hand/summary/transaction/expiry/stock-in-out/item-history, read-only over inventory tables), `dashboard` (read-only aggregates), `aggregation` (internal), `upload` (S3 presign). `user`/`role`/`company` are IAM/Platform projections — implement as thin transport that calls iam-service, **no tables**.

**Phase 6 — Integration / infra**
`consumer.oms`, `consumer.wms`, `consumer.iam`, `consumer.platform`, `consumer.message` (Kafka consumers + outbox), `cron.job` (inventory.period daily, draft-checking cleanup). Preserve topic/event contracts from 02-database §Integration.

> Each phase ships independently testable. A module's endpoint list comes straight from [`03-api-contract.md`](./03-api-contract.md); its tables/fields/enums from [`02-database.md`](./02-database.md).

---

## 6. Cross-cutting concerns

- **Tenant bootstrap:** `consumer.iam` handles `PROJECT_CREATED` (WMS app) → generate default `metadata`, custom fields + mappings, 5 system zones (INBOUND/OUTBOUND/STORAGE/DAMAGED/PACKING), default `configuration`. Mirror the Nest pipeline.
- **Permissions:** port `EWMSPermissionCode` (~94 codes) into `internal/constants`; map each RPC procedure → required code in `cmd/api/auth.go` (iam-service `procedureRules` style). `@Permissions([])` → authenticated-only.
- **Dynamic custom fields:** `custom_field` (defs) + `custom_field_mapping` (per-entity binding w/ `is_head`/`next` linked-list ordering + denormalized `custom_field` JSONB). Preserve linked-list reorder semantics in the usecase.
- **Events/outbox:** every state transition that the Nest code emitted over the broker (order→picking→packed, putaway→inbound status, etc.) becomes an `outbox.Insert` in the same tx, consumed by `consumer.wms`.
- **Public checking endpoint:** unauthenticated RPC; tenant validated via iam-service (`PROJECT_CHECK_EXIST`) — exclude from auth interceptor like iam's public procedures.

---

## 7. Target web layout (mirror iam-web)

`apps/wms-web` — Next.js 15 + React 19 + AntD 5 + `@connectrpc/connect-query` + next-intl + SCSS modules. **No axios, no `wms-models` import.** Reuse `@vtuanjsorg/ui` + `@vtuanjsorg/api-client`.

- **Transport/auth:** reuse iam-web `src/lib/{transport,interceptors,auth,refresh-token,connect-error}.ts` patterns. WMS's `X-TENANT-ID` (= selected project id) is attached in the auth interceptor as request metadata; JWT via `Authorization: Bearer` (note: legacy WMS sent raw JWT with no `Bearer` — the new Go service follows iam's `Bearer` convention).
- **Tenant selection:** port the WMS `/token` project-selection flow into the iam-web login/token pattern (store selected project, expose via `CommonProvider`).
- **Feature folders:** one `use*` hook in `_logic/`, presentational in `_ui/`, page is a thin client shell. Lists use `PageCard` + `FilterForm` + `BaseTable`; details use `Tabs` + `*Tab` components.
- **Page coverage:** every route in [`04-pages.md`](./04-pages.md) maps to a `(private)/...` route; each old `*.service.ts` axios call → `WmsXxxQuery.<method>` connect-query hook. Public driver-register pages → `(public)/...`.
- **Specialized UI preserved:** Mapbox location maps, barcode/QR/RFID label printing (`react-to-print`/`react-barcode`), Excel (`xlsx`) — port as-is into components; they're transport-agnostic.

---

## 8. Verification & sequencing

- **Per module:** unit tests (mock repo) for usecase logic + `usecase/integration_test.go` (real DB, tx-isolated, `TRUNCATE` in SetupTest) per the integration-test rule. Transport tests for proto mapping.
- **Per phase:** `just generate && just proto && just sqlc wms-service && just mock wms-service`, then `bazel test //apps/wms-service/...`. Run `just check` before pushing.
- **Web:** `vitest` component tests + Playwright e2e (browser-test skill) against `localhost:3000`.
- **Data migration (later, separate effort):** Mongo→Postgres ETL per collection respecting the FK order in §4.4 and the ledger rules in §4.2. Out of scope for the code re-platform; the `migration` table tracks per-tenant runs.

### Recommended delivery order
1. Scaffold `apps/wms-service` skeleton (cmd/api, config, interceptors, one health RPC) + `proto/wms/v1/common.proto` + `apps/wms-web` shell (login/token/tenant-select, AppLayout). Prove the Connect-RPC + auth + tenant loop end-to-end.
2. Phase 0 → 5 backend modules, each with its web pages following right behind (vertical slices keep the frontend always demoable).
3. Phase 6 consumers/cron last (they depend on the domain write paths emitting events).

---

## 9. Open decisions to confirm before coding

1. **Cross-service access to User/Role/Company/Warehouse:** synchronous Connect calls to `iam-service` per request, vs. a local read-model synced over Kafka. (Recommend: start synchronous, add caching if latency demands.)
2. **Mobile surface:** ship mobile RPCs now (full parity) or defer until web is complete.
3. **PostGIS dependency** for `point` geospatial — confirm it's acceptable in the Postgres deployment, else degrade to lat/lon + bounding-box queries.
4. **Reporting:** compute live over `inventory_trans`/`inventory_period` (port Nest aggregation) vs. a future read-optimized rollup.
