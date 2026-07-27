# OMS + TMS → Unified `wms-service` Merge Plan

> **Decision:** OMS and TMS are folded into the existing `apps/wms-service` (Go + Postgres) as
> additional modules of **one service, one database, one proto package**. No `apps/oms-service`
> or `apps/tms-service` is created.
>
> This document extends [`05-migration-plan.md`](./05-migration-plan.md), which stays the
> authority on layering, conventions, and the WMS-only module set. Everything here is *additive*:
> where the two disagree, 05 wins for WMS modules, 06 wins for OMS/TMS modules and for the
> reconciliation of shared entities.
>
> Source of truth for *what* to build: `wareflex-monorepo/apps/{oms,tms}-service/src/libs/modules/`
> and `wareflex-monorepo/packages/{oms,tms}-models/`. There is **no** `docs-oms-migration` /
> `docs-tms-migration` reference set yet — see §10.1.

---

## 1. Why unify (the evidence)

Measured against the legacy monorepo:

| Service | Modules | Owns collections | Controllers | HTTP endpoints | TS files | LOC |
|---|---|---|---|---|---|---|
| oms-service | 34 | 17 | 46 | 151 | 681 | ~34.5k |
| tms-service | 38 | 24 | 55 | 199 | 713 | ~36.3k |
| wms-service | 43 | ~30 | 78 | 301 | 1037 | ~56k |

**18 modules exist in all three services:** `aggregation, company, consumer.iam, consumer.message,
consumer.oms, consumer.platform, counter, dashboard, label, metadata, migration, partner, point,
product, report, role, storage, user, user.setting`. OMS∩WMS adds `inbound.order, outbound.order,
inventory, product.group, warehouse, cron.job`; TMS∩WMS adds `custom.field, custom.field.mapping,
upload`.

The duplication is not just nominal — the models are near-identical. Verified diffs:

- `partner/base.ts` — WMS vs OMS differ by two fields (`source?: EPartnerSource`, the `RefPartner`
  helper); WMS vs TMS differ by base-interface only (`BaseEntity` vs `TMSEntity`) plus `address?`.
- `point/base.ts` — WMS vs OMS/TMS differ by a single `no: string` field and the `RefPoint` helper.
- `label/base.ts` — OMS is byte-identical to WMS; TMS differs only in base interface.
- `product/base.ts` — OMS is the superset and source of truth; WMS already imports
  `ConversionUnit` **from `oms-models`** and carries a `refOMS` back-pointer.

So ~half of each service is the same master data implemented three times, kept in sync by a broker.
Nine of those shared modules (`counter, product, product_group, partner, label, point, report,
storage, warehouse`) are **already migrated** in `apps/wms-service` — the unified service gets them
for free.

**What the merge deletes.** These `wareflex-broker` round-trips become in-process function calls:

| Broker contract | Becomes |
|---|---|
| `INVENTORY_LIST_FOR_OMS`, `INVENTORY_LIST_FOR_OMS_V`, `INVENTORY_SUMMARY`, `INVENTORY_REPORT_FOR_OMS(_WO_PAGING)`, `INVENTORY_REPORT_EXPIRY_DATE_FOR_OMS`, `INVENTORY_EXPORT_EXPIRY_DATE_FOR_OMS` | A query over the local `inventories` / `inventory_trans` tables |
| `PRODUCT_REQUIRE_SYNC`, `PRODUCT_UPDATE` flow, `PRODUCT_GET`, `PRODUCT_CHECK_METADATA` (×3 services) | One `products` table; no sync at all |
| `INBOUND_ORDER_CREATE_FROM_OMS`, `OUTBOUND_ORDER_CREATE_FROM_OMS`, `INBOUND_ORDER_GET`, `OUTBOUND_ORDER_GET` | A usecase call inside one `transaction.WithTx` |
| `ORDER_CREATE_FROM_OMS`, `TRANSPORTATION_ORDER_CREATE_FROM_OMS`, `SUB_ORDER_*`, `ORDER_POINTS_LIST_FOR_OMS`, `SHIPMENTS_LIST_FOR_OMS`, `SHIPMENT_ITEMS_FOR_OMS` | Same |
| `OUTBOUND_ORDER_FLOW.*` (31 flow constants), `INBOUND_ORDER_FLOW.*` (23), `TRANSPORTATION_ORDER_FLOW.*` (17) — the OMS↔WMS status-mirroring dance | Direct status writes in one transaction; the multi-system status columns (`E_OMSStatus` / `E_WMSStatus*` / `E_TMSStatus` on the same order) stop being eventually-consistent |
| `consumer.oms` / `consumer.wms` / `consumer.tms` module trios in each service | Deleted |

Broker traffic to **IAM and Platform** (`PROJECT_*`, `USER_*`, `ROLE_FIND`, `WAREHOUSE_*`,
`TRUCKING_*`, `COMPANY_SAAS_*_UPDATED`) is **not** eliminated — those services stay external and
keep their event/RPC contracts (`consumer.iam`, `consumer.platform`).

---

## 2. Current state of the target

`apps/wms-service` has 17 modules migrated: `adjust_request, attachments, checking, counter,
iam_projection, inbound_order, inventory, label, outbound_order, partner, point, product, report,
storage, transfer_request, unit_load, warehouse`, with matching protos in `proto/wms/v1/` and 16
goose migrations in `sql/migration/`.

Progress is tracked in `/TASKS-CHECKLIST.md` (generated from `/task.json`): waves 0–5 backend
modules are done; remaining WMS work is receipt/putaway, batch/picklist/packing/delivery, dashboard,
the consumers, cron, and all `wms-web` pages.

**Convention drift to note:** 05-migration-plan says `tenant_id`; the code actually shipped
**`org_id`** (see `sql/migration/016_outbound_orders.sql`). **OMS/TMS tables use `org_id`.** Other
shipped conventions to follow: `id TEXT PK DEFAULT gen_random_uuid()`, `created_at/updated_at`,
`created_by_id/updated_by_id`, `deleted_at`, `version INT`, unique business codes as
`UNIQUE (org_id, code) WHERE deleted_at IS NULL`, enums as Postgres `CREATE TYPE`, embedded
snapshots as `JSONB`, line items as child tables.

---

## 3. The naming problem (read this before anything else)

Merging three services into one namespace creates two distinct kinds of collision. Getting this
wrong is the single most expensive mistake available here.

### 3.1 Same name, **same** entity → unify into one table

These are the duplicated master-data entities. One table, superset of fields, one module, one proto
service. Where WMS already shipped the module, **extend it** — do not create a second one.

| Entity | Status in `wms-service` | Action |
|---|---|---|
| `counter` | shipped | Reuse as-is. OMS/TMS doc numbers mint from the same `counters` table (distinct `name` keys). |
| `product` | shipped (read-only, synced from OMS) | **Extend to a writable master.** Add OMS's `unitSalePrice`, `unitCostPrice`, `skuIsBarcode`, combo `volume`/`totalValue`. Add the OMS create/update/import RPCs. Drop `ref_oms`. |
| `product_group` | shipped | Add OMS's endpoints if they differ; otherwise reuse. |
| `partner` | shipped | Add `source` (`EPartnerSource`) if not present; verify TMS's extra fields. One `partners` table serves all three. |
| `point` | shipped | Add `no` (OMS/TMS have it, WMS does not) as nullable + code-minted. |
| `label` | shipped | Reuse as-is (models are identical). |
| `storage` | shipped (no table, S3 presign) | Reuse. TMS `upload` folds in here. |
| `report`, `dashboard`, `aggregation` | `report` shipped | Keep one module each; add OMS/TMS report kinds as additional RPCs over the unified tables. |
| `metadata` | not yet | Build once (WMS wave-0 item), serve all three. |
| `user.setting` | not yet | One table, superset of the three field sets. |
| `custom.field`, `custom.field.mapping` | not yet | Build once (WMS + TMS share the design, incl. `is_head`/`next` linked-list ordering). |
| `location` (province/district/ward reference data) | not yet | Build once as shared reference data. Note OMS/TMS **own** these collections; WMS reads them from Common over the broker today. |
| `user`, `role`, `company` | `iam_projection` shipped | Reuse. TMS additionally *owns* a `company` collection — check whether it is a projection cache; if so, drop it in favour of `iam_projection`. |
| `migration` | not yet | One bookkeeping table. |

### 3.2 Same name, **different** entity → must be namespaced

These are the traps. Same module name, genuinely different aggregates:

| Name | WMS meaning | OMS/TMS meaning | Resolution |
|---|---|---|---|
| `inbound.order` | Warehouse execution doc (`wms_status`, `ref_oms` back-pointer) — **shipped** as `inbound_orders` | Order-management doc carrying `E_OMSStatus` **and** `E_WMSStatusInbound` **and** `E_TMSStatus` | New module `oms_inbound_order` → table `oms_inbound_orders` + `oms_inbound_order_items`. FK to `inbound_orders.id`. |
| `outbound.order` | Warehouse execution doc — **shipped** as `outbound_orders` | Order-management doc (verified: different `general`, adds `remark{order,warehouse,transporter}`, `Shipper`, `OrderTransporter`, tri-status) | New module `oms_outbound_order` → `oms_outbound_orders` + items. FK to `outbound_orders.id`. |
| `inventory` | Owner of the balance + ledger — **shipped** | Read-only projection (`InventoryAvailable`, `InventorySummary`; **no collection**) | No new table. OMS's inventory RPCs become read queries on the shipped `inventories`/`inventory_trans`. |
| `warehouse` | = the tenant/org; **no table** (projection RPC shipped) | OMS **owns** a `warehouses` collection (provider `RefCompany`, `platformId`, address, status) | See §3.3 — the one genuine architectural conflict. |
| `shipment` | — | OMS shipment ≠ TMS shipment (verified: different fields, different status enums) | Two modules: `oms_shipment`, `tms_shipment`. |
| `order` | — | TMS `order` / `order.point` / `order.sub` | `tms_order`, `tms_order_point`, `tms_order_sub`. |
| `product.import` | — | TMS-specific staging table | `tms_product_import` (writes into the unified `products`). |

**Rule: an OMS/TMS module keeps its bare name only if §3.1 says it unifies. Otherwise it is
prefixed `oms_` / `tms_` — module dir, table name, proto file, and proto service alike.**

### 3.3 The `warehouse` conflict — decide before Wave A

WMS models warehouse as the tenant discriminator (`org_id`, plus a `warehouse_code` string on order
tables). OMS owns a real `warehouses` table — a directory of warehouses with a provider company,
`platformId`, and an approval status, populated from Platform.

Recommendation: **adopt OMS's `warehouses` table as canonical**, keep `org_id` as the tenant key,
and have `warehouse_code` on the WMS order tables resolve against it (soft reference first, FK only
after data reconciliation). The shipped `warehouse` projection module then reads locally instead of
calling IAM. Flagged as a risk in §9 — it is the only place where the merge changes an already-
shipped WMS contract.

---

## 4. Module inventory for the merge

### 4.1 OMS — new modules to build (17)

Owning a table: `oms_inbound_order`, `oms_outbound_order`, `oms_shipment`, `spot_order`,
`transportation_order`, `transporter`, `system_setting`, `warehouse` (§3.3), `location`,
`metadata`, `user_setting`, `migration`.

No table (service/projection/integration): `geo`, `inventory` (→ queries on WMS tables),
`order_source`, `transport` (3PL adapters: GHN, GHTK, Lalamove, NinjaVan, Ahamove — outbound HTTP
clients + webhook receivers), `dashboard`, `aggregation`, `company`/`role`/`user` (→
`iam_projection`), `cron.job`.

Deleted outright: `consumer.wms`, `consumer.tms`, `consumer.oms`, `consumer.message` (the parts that
served WMS/TMS; the IAM/Platform parts survive in the shared consumers).

### 4.2 TMS — new modules to build (20)

Owning a table: `tms_order`, `tms_order_point`, `tms_order_sub`, `tms_shipment`, `truck`, `driver`,
`stop_point`, `sale_contract`, `status`, `view`, `tms_product_import`, `custom_field`,
`custom_field_mapping`, `outbox_message`.

No table: `control_tower` (live ops view over orders/shipments/trucks), `socket` (real-time push —
see §8), `dashboard`, `aggregation`, `report`, `upload` (→ `storage`), `auth` (→ existing IAM
interceptor).

Deleted: `consumer.oms`, `consumer.tms`, `consumer.wms`, `consumer.message` internals.

### 4.3 Largest new aggregates (by legacy model size — plan effort accordingly)

`driver` (161 lines), `truck` (138), `oms outbound.order` (123), `tms order` (95), `oms
inbound.order` (92), `oms transport` (88 + 5 carrier adapters), `tms view` (87), `spot.order` (81),
`transportation.order` (66), `oms shipment` (63), `sale.contract` (47), `order.sub` (46),
`order.point` (39), `control.tower` (35), `stop.point` (34).

---

## 5. Proto layout

Keep everything under the existing `proto/wms/v1/` package — one service, one Connect namespace, one
generated client. Do **not** create `proto/oms/v1` or `proto/tms/v1`; that would re-introduce the
boundary the merge is removing.

- File per module, prefixed to match §3.2: `oms_inbound_order.proto`, `oms_outbound_order.proto`,
  `spot_order.proto`, `transportation_order.proto`, `transporter.proto`, `oms_shipment.proto`,
  `tms_order.proto`, `tms_order_point.proto`, `tms_order_sub.proto`, `tms_shipment.proto`,
  `truck.proto`, `driver.proto`, `stop_point.proto`, `sale_contract.proto`, `control_tower.proto`,
  `status.proto`, `view.proto`, `custom_field.proto`, `custom_field_mapping.proto`,
  `metadata.proto`, `location.proto`, `system_setting.proto`, `user_setting.proto`.
- Shared messages go in the existing `proto/wms/v1/common.proto` (`Metadata`, `Attachment`,
  `RefEntity`, `RefPartner`, `ProductMeasure`, …). OMS/TMS additions — `RefCompany`, `RefTruck`,
  `RefDriver`, `OrderItem`, `OrderTransportation`, `Port`, `Location` — land there too.
- Enums keep their **legacy string values** (`E_OMSStatus`, `E_TMSStatus`, `EShipmentStatus`,
  `ETruckType`, `ETrailerType`, …) for data/API compatibility.
- If the `wms` proto package name becomes misleading for a tri-domain service, renaming it is a
  breaking change — do it **once, before OMS/TMS RPCs ship**, or never. See §9.
- After every `.proto` edit: `just proto` (regenerates `libs/gobuf/` + `libs/tsbuf/`, both committed).

---

## 6. Database

One database, one schema, `org_id` on every table.

### 6.1 Migration ordering (continues from `016_outbound_orders.sql`)

Respect FK dependencies:

1. **Shared foundations** — `metadata`, `locations` (province/district/ward), `custom_fields`,
   `custom_field_mappings`, `system_settings`, `user_settings`, `migrations`.
2. **Warehouse registry** — `warehouses` (§3.3).
3. **Shared master-data extensions** — `ALTER` the shipped `products`, `partners`, `points` to the
   superset columns (expand-contract: add nullable, backfill, then constrain).
4. **TMS master data** — `trucks`, `drivers`, `sale_contracts`, `statuses`, `views`,
   `tms_product_imports`.
5. **OMS orders** — `oms_inbound_orders(+_items)`, `oms_outbound_orders(+_items)`, `spot_orders`,
   `transportation_orders`, `transporters`, `oms_shipments(+_items)`.
6. **TMS orders** — `tms_orders(+_items)`, `tms_order_points`, `tms_order_subs`, `tms_shipments`,
   `stop_points`, `outbox_messages`.

### 6.2 Rules carried over

Line items → child tables. Snapshots/refs/config → `JSONB`. Idempotency keys → unique constraints.
Optimistic concurrency via `version` + CAS. Soft delete via `deleted_at`. Composite indexes lead
with `org_id`. `TRUNCATE` in integration-test `SetupTest`.

### 6.3 Cross-domain FKs — the payoff

Model these as real columns now that they are in one database: `oms_outbound_orders.wms_order_id →
outbound_orders.id`, `oms_inbound_orders.wms_order_id → inbound_orders.id`,
`transportation_orders.tms_order_id → tms_orders.id`, `tms_order_subs.shipment_id →
tms_shipments.id`. The legacy `refOMS` / `refWMS` JSONB snapshots stay only where the API contract
exposes them.

---

## 7. Status choreography → transactions

The single biggest behavioural change. Today an outbound order's `E_OMSStatus`, `E_WMSStatusOutbound`
and `E_TMSStatus` live in three databases and are reconciled by 31 `OUTBOUND_ORDER_FLOW` constants
flowing over the broker (`consumer.wms/order.outbound.controller.ts` → `changeWMSStatus` pipeline,
and mirrors in the other direction).

After the merge, one usecase writes all three status columns inside one `transaction.WithTx`. Port
each flow constant to an explicit state-transition guard in the usecase (the allow-lists in the
legacy consumer controllers are the specification), and keep an activity/audit row per transition
so the existing timeline UIs keep working. **Do not** keep the broker hop "for safety" — a
transactional write and an eventual-consistency retry loop over the same rows will conflict.

Events that still leave the service (to IAM/Platform/Activity, or to external 3PLs) go through the
transactional outbox, unchanged.

---

## 8. Cross-cutting

- **Permissions.** Port `EOMSPermissionCode` and `ETMSPermissionCode` into `internal/constants`
  alongside the WMS codes, and extend the `procedureRules` map in `cmd/api/auth.go`. Check for
  code-string collisions between the three enums before merging them into one namespace.
- **Multi-app licensing.** Platform emits `COMPANY_SAAS_OMS_UPDATED` / `_TMS_` / `_WMS_` — an org
  may be entitled to one domain and not another. The unified service must enforce entitlement
  per-RPC (an interceptor keyed off the procedure's domain prefix), not per-deployment.
- **3PL integrations** (`oms/transport`: GHN, GHTK, Lalamove, NinjaVan, Ahamove) — outbound HTTP
  clients plus inbound webhook endpoints (`*_WEBHOOKS_RECEIVED`). Webhooks are public, unauthenticated
  routes; they need signature verification and an idempotency key, and they do not fit the Connect
  RPC surface cleanly — mount them as plain HTTP handlers on the same mux.
- **Real-time (`tms/socket`, `control.tower`).** TMS pushes live updates over Socket.IO
  (`SOCKET_EMIT`). Connect supports server streaming — prefer a streaming RPC over reintroducing a
  socket server. This needs a decision (§9) and is the least mechanical port in the set.
- **Cron.** OMS `cron.job` joins the deferred WMS `cron.job` task (`wms-6.6`, currently blocked on
  "no existing cron pattern in repo"). Decide once for all three.
- **Mobile surfaces.** TMS `stop.point/mobile.ts`, `order.sub/detail.mobile.ts` and the WMS mobile
  controllers all become `Mobile*` RPCs on the same service, per 05 §3.

---

## 9. Web

Backend-only was the chosen scope; the frontend consequence still needs deciding. Legacy has three
Next.js apps (`oms-web`, `tms-web`, `wms-web`); this repo has `apps/wms-web`. Options: one app with
domain-segmented routes (matches the unified backend and the single generated client), or three apps
sharing `libs/ts/*` and one `@vtuanjsorg/api-client`. **Recommend one app** — three apps against one
Connect client mostly duplicates layout, auth, and org-selection code. Not decided here; it does not
block any backend wave.

---

## 10. Risks and open decisions

1. **`warehouse` reconciliation (§3.3)** — the only change to already-shipped WMS behaviour. Decide
   before Wave A; it dictates the `warehouses` migration and the `warehouse` projection module.
2. **Proto package name** — keep `wms.v1` for a tri-domain service, or rename before OMS/TMS RPCs
   ship. Renaming later is breaking. Recommend: keep it, document that `wms` means "the unified
   fulfilment service".
3. **Permission-code collisions** across the three legacy enums — must be audited, not assumed.
4. **Entitlement enforcement** for orgs licensed to a subset of OMS/WMS/TMS (§8). Without it, the
   merge silently grants every org every domain.
5. **Real-time strategy** for control tower / socket (§8).
6. **Service size.** The unified service is ~650 legacy endpoints and ~60 modules. It stays one
   Bazel target and one deployment; if that becomes unwieldy, the split axis is *deployment*
   (same binary, different replica sets by route) rather than *code*.
7. **Data migration** (Mongo → Postgres, three source databases into one) is a separate effort, out
   of scope here. It gets materially harder than the WMS-only ETL: `_id` collisions across the three
   databases, and the tri-status reconciliation of orders that are mid-flight at cutover.
8. **No reference docs for OMS/TMS.** `docs-wms-migration/02-database.md`, `03-api-contract.md` and
   `04-pages.md` have no OMS/TMS equivalent. This plan is derived from the source tree directly;
   per-module field/endpoint fidelity still requires reading `{oms,tms}-models` and the controllers
   at build time. Generating the equivalent doc set first is the recommended de-risking step (§11).

---

## 11. Sequencing

Two hard constraints: the remaining **WMS waves 6–9 backend modules are unaffected** and can run in
parallel throughout; and every OMS/TMS module that touches shared master data must wait for that
master data to be reconciled.

**Wave A — reference + decisions (no code).**
Generate `docs-oms-migration` / `docs-tms-migration` (database, api-contract, pages) mirroring the
existing WMS set. Resolve open decisions 1–4. Audit permission codes. Deliverable: an
`oms-tms-task.json` + checklist in the same format as `/task.json`.

**Wave B — shared foundations.**
- [x] `metadata` — one `metadata` table + `MetadataService` serving all three domains. Type enum is the
  union of the three legacy enums (`ProductUOM, ProductType, WarehouseType, Label, ComboUOM, VehicleType`),
  legacy PascalCase values preserved. The `PRODUCT_CHECK_METADATA` broker round-trip is now a local
  query (`CountProductsUsingUom`); the system catalog (92 entries) is generated from
  `common-data` and seeded idempotently by `ResyncMetadata`. Migration `017_metadata.sql`.
- [x] `location` — one set of `provinces`/`districts`/`wards` (VN administrative divisions) replacing the
  duplicated OMS and TMS collections. **Deliberately global: no `org_id`** — the division catalog is not
  tenant-owned. PK is the official division code, so `parent_code` is a real FK. Read-only module (no
  aggregate, no repository, query usecase only) and **public** (unauthenticated), matching legacy TMS
  `/public/locations/*`. Migration `018_locations.sql`. Catalog rows land via the data-migration ETL (§10.7).
- [x] `user_setting` — one `user_settings` table, unique per `(org_id, user_id)`, replacing the identical
  module in all three services. The legacy read-create-update round trip becomes a single
  `INSERT … ON CONFLICT … SET setting = setting || jsonb_build_object(key, data)`, so concurrent writes to
  different keys no longer clobber each other. User id comes from the auth context, never the request.
  Migration `019_user_settings.sql`.
- [ ] `custom_field(+mapping)`, `system_setting`, `migration`;
`warehouses` per §3.3; the expand-contract `ALTER`s that widen `products`, `partners`, `points` to
the superset. Nothing else can start cleanly until this lands.

**Wave C — TMS master data.** `truck`, `driver`, `sale_contract`, `status`, `view`,
`tms_product_import`, `stop_point`. Independent of OMS; fully parallelizable.

**Wave D — OMS order layer.** `oms_inbound_order`, `oms_outbound_order` (these carry the §7
transactional status choreography against the shipped WMS orders), `order_source`, `oms inventory`
read RPCs, `transporter`.

**Wave E — TMS order layer.** `tms_order`, `tms_order_point`, `tms_order_sub`, `tms_shipment`,
`outbox_message`.

**Wave F — the connective tissue.** `transportation_order` (OMS→TMS), `spot_order`, `oms_shipment`,
`control_tower`. These are the modules whose legacy implementation was mostly broker plumbing;
they shrink the most.

**Wave G — external edges.** `transport` 3PL adapters + webhooks, real-time push, cron, dashboards
and the OMS/TMS report kinds, then the web work per §9.

Per-module definition of done is unchanged from 05 §8: unit tests with mock repos, an
`usecase/integration_test.go` against a real DB, `just generate && just proto && just sqlc
wms-service && just mock wms-service`, `bazel test //apps/wms-service/...`, and `just check` before
pushing.
