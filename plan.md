# WMS Re-Platform — Detailed Implementation Plan

> Migrate WMS (`apps/wms-service` NestJS/Mongo + `apps/wms-web` Next.js/axios) into this monorepo as **`apps/wms-service`** (Go + Postgres) and **`apps/wms-web`** (Next.js + AntD + Connect-RPC), mirroring `iam-service` / `iam-web`.
>
> Reference (the *what*): [`docs-wms-migration/02-database.md`](./docs-wms-migration/02-database.md), [`03-api-contract.md`](./docs-wms-migration/03-api-contract.md), [`04-pages.md`](./docs-wms-migration/04-pages.md).
> Conventions (the *how*): [`docs-wms-migration/05-migration-plan.md`](./docs-wms-migration/05-migration-plan.md) §2 + `CLAUDE.md` + `.claude/rules/*`.
>
> This document adds the concrete **DB schema (DDL)** and **API contract (proto services)** for review. SQL is PostgreSQL; proto is `proto/wms/v1/`.

---

## 0. Global conventions

### 0.1 Base columns (every business table)
```sql
-- included verbatim in every table below as "<base columns>"
  id              text        PRIMARY KEY,          -- idutil.Uuidv7()
  org_id       text        NOT NULL,             -- = IAM project id (warehouse)
  created_at      timestamptz NOT NULL DEFAULT now(),
  updated_at      timestamptz,
  created_by_id   text,                             -- actor from ctx (cserver.UserIDFromCtx)
  updated_by_id   text,
  deleted_at      timestamptz,                      -- soft delete
  version         integer     NOT NULL DEFAULT 0    -- optimistic lock (CAS)
```
- Every query is org-scoped (`WHERE org_id = @org_id AND deleted_at IS NULL`).
- Business code uniqueness: `UNIQUE (org_id, code)` — **except `batch_orders`** (no unique `code` in source; preserve).
- Indexes lead with `org_id`. Soft-deleted rows excluded from unique via partial index `WHERE deleted_at IS NULL`.

### 0.2 Embedded sub-doc strategy
| Source shape | Postgres |
|---|---|
| `items[]` line arrays **that are searched (by sku/name) or whose lines/locations are mutated by a web endpoint** (inbound/receipt/put-away/outbound/batch/picklist, adjust, transfer) | **child table** `<parent>_items` (FK `org_id,<parent>_id`, own `id`, `seq`) |
| `items[]` line arrays **only ever loaded/saved whole, not searched** (unit_load, packing, delivery_note) | **JSONB** column on the parent |
| `locations[]` inside item rows where a web endpoint mutates a single location (put-away remove-location/remove-planning, picklist update-locations) | **child table** `<parent>_item_locations` (FK `org_id,<item>_id`) |
| `locations[]` inside item rows only written whole (packing, delivery_note) | **JSONB** nested inside the parent's `items` JSONB |
| `WarehouseLocationItem[]` on locations | **child table** `warehouse_location_items` (updated by inventory job, one row per inventory entry) |
| `capacityByUOMs[]`, `additionalUOMs[]`, `ProductCombo[]`, `InventoryPeriodLocation[]` (config / snapshots; not queried per-element) | **JSONB** column on the parent |
| RefUser / RefPartner / RefEntity / Metadata (uom, packageHU, productType, labels) snapshots | **JSONB** column (denormalized; not FK) |
| `attachments[]` / `attachment` (single) on any entity | **`attachments` shared table** (polymorphic: `ref_id + ref_type + seq`; no inline jsonb) |
| `dimension`, `measure`, `general`, `transportation`, `address`, `label` | **JSONB** |
| `Point.location` GeoJSON | plain `latitude`/`longitude` `double precision` columns (no PostGIS for MVP) |

> Rationale: a sub-array is **relational** only when it is searched/filtered independently, partially mutated by a (non-mobile) endpoint, updated by a background job, or joined from elsewhere. Otherwise — config, snapshots, or arrays only ever loaded and saved whole with their parent — it is **JSONB**. (Mobile-only single-item mutation endpoints don't count, since the Mobile surface is deferred — §10. JSONB→child-table promotion is a later expand migration if a need emerges.)

### 0.3 Enums
Postgres `CREATE TYPE ... AS ENUM` with **identical string values** to the WMS TS enums (API/data compatibility). Listed per domain below.

### 0.4 Proto / RPC conventions
- `proto/wms/v1/<module>.proto`; `package wms.v1`; `option go_package = ".../libs/gobuf/wms/v1;wmsv1"`.
- One `service` per module; one `rpc` per documented endpoint. Mobile endpoints = extra rpcs prefixed `Mobile` — **deferred out of MVP** (build web parity first; see §10). The `Mobile*` rpcs listed below are kept for reference only and are NOT built in the initial phases.
- Lists: request embeds `wms.v1.ListInput`; response is `repeated <T>` + `shared.v1.Pagination`.
- Shared messages in `common.proto`: `Metadata`, `Attachment`, `Dimension`, `RefEntity`, `RefPartner`, `RefUser`, `ProductMeasure`, `Address`, `ListInput`, `DateRange`.
- Permission per rpc recorded in `cmd/api/auth.go` `proceduleRules` (code from `EWMSPermissionCode`). `[]` = authenticated-only; public = excluded from auth interceptor.

```proto
// common.proto (shared) — abbreviated
message ListInput {
  Sort sort = 1; Paging paging = 2; string search = 3;
  repeated string selects = 4; repeated string join = 5;
}
message Sort { string sort_by = 1; string sort_type = 2; } // ASC|DESC
message Paging { int32 current_page = 1; int32 page_size = 2; }
message DateRange { google.protobuf.Timestamp from = 1; google.protobuf.Timestamp to = 2; }
message Metadata { string id=1; string org_id=2; string vi=3; string en=4; string type=5;
  bool system=6; string abr=7; int32 priority=8; string group=9; int32 code=10; bool is_used=11; }
message Attachment { string id=1; string code=2; string name=3; string image_url=4; string type=5;
  string extension=6; bool is_cover=7; string uid=8; }
message Dimension { double length=1; double width=2; double height=3; }
message RefEntity { string id=1; string code=2; string name=3; string phone=4; }
message RefPartner { string id=1; string code=2; string name=3; string company_name=4;
  string representative=5; string phone=6; string email=7; string address=8; }
```

---

## 1. Master Data & Warehouse

### 1.1 Enums
```sql
CREATE TYPE product_type        AS ENUM ('SINGLE','COMBO');
CREATE TYPE storage_type        AS ENUM ('NORMAL','AIR_CONDITION');
CREATE TYPE outbound_method     AS ENUM ('FIFO','FEFO','LIFO');
CREATE TYPE zone_type           AS ENUM ('FLOOR','RACK');
CREATE TYPE zone_function       AS ENUM ('INBOUND','OUTBOUND','STORAGE','DAMAGED','PACKING');
CREATE TYPE location_status     AS ENUM ('AVAILABLE','UNAVAILABLE','OCCUPIED');
CREATE TYPE partner_status      AS ENUM ('ACTIVATED','DEACTIVATE');
CREATE TYPE partner_source      AS ENUM ('WAREFLEX','NON_WAREFLEX');
CREATE TYPE label_entity        AS ENUM ('ReceiptNote','PutAwayNote','Picklist','DeliveryNote');
```

### 1.2 DDL

```sql
-- products (synced from OMS; no create/update API)
CREATE TABLE products (
  <base columns>,
  code             text NOT NULL,
  type           product_type NOT NULL,
  general        jsonb NOT NULL,           -- ProductGeneral (name,sku,barcode,uom,group,...)
  storage_type   storage_type,
  customer       jsonb,                    -- RefPartner
  measure        jsonb,                    -- ProductMeasure
  ref_oms        jsonb,                    -- RefOMS
  is_used        boolean,
  additional_uoms jsonb,                   -- AdditionalUOM[] (loaded/saved whole with product; not searched)
  combo_items    jsonb                     -- ProductCombo[] (COMBO products only; loaded/saved whole)
);
CREATE UNIQUE INDEX uq_products_code ON products (org_id, code) WHERE deleted_at IS NULL;
-- NOTE: additional_uoms / combo_items kept as JSONB (no independent query/mutation of UOM or combo rows).

-- product_groups
CREATE TABLE product_groups (
  <base columns>,
  code       text NOT NULL,
  status   text NOT NULL,                  -- EProductGroupStatus
  name     text NOT NULL,
  customer jsonb                           -- RefPartner
);
CREATE UNIQUE INDEX uq_product_groups_code ON product_groups (org_id, code) WHERE deleted_at IS NULL;

-- partners (customers)
CREATE TABLE partners (
  <base columns>,
  code         text NOT NULL,
  general    jsonb NOT NULL,               -- {types[],tax,companyName,companyPhone,companyEmail,officeAddress}
  registered jsonb,
  contact    jsonb,
  bank       jsonb,
  status     partner_status NOT NULL,
  source     partner_source NOT NULL DEFAULT 'NON_WAREFLEX'
);
CREATE UNIQUE INDEX uq_partners_code ON partners (org_id, code) WHERE deleted_at IS NULL;

-- labels
CREATE TABLE labels (
  <base columns>,
  name   text NOT NULL,
  color  text NOT NULL,
  entity label_entity NOT NULL
);

-- warehouse_zones
CREATE TABLE warehouse_zones (
  <base columns>,
  code                        text NOT NULL,
  prefix                    text NOT NULL,
  type                      zone_type NOT NULL,
  "row"                     integer NOT NULL DEFAULT 1,
  "column"                  integer NOT NULL DEFAULT 1,
  level                     integer,        -- required when RACK
  bin_count                 integer,
  dimension                 jsonb,
  capacity_by_ton           double precision,
  remark                    text,
  system                    boolean NOT NULL DEFAULT false,
  function                  zone_function NOT NULL,
  name                      text NOT NULL,
  is_used_capacity_by_ton   boolean,
  is_used_capacity_by_uoms  boolean,
  capacity_by_uoms          jsonb,          -- CapacityByUOM[] (config; loaded/saved whole, not queried per-UOM)
  separator_location_symbol text DEFAULT '.',
  is_used_zone_prefix       boolean DEFAULT true,
  default_row_name          text
);
CREATE UNIQUE INDEX uq_zones_code ON warehouse_zones (org_id, code) WHERE deleted_at IS NULL;

-- warehouse_locations
CREATE TABLE warehouse_locations (
  <base columns>,
  code                       text NOT NULL,
  zone                     jsonb NOT NULL,  -- RefEntity (parent zone)
  zone_id                  text NOT NULL,   -- extracted for FK/joins
  dimension                jsonb,
  capacity_by_ton          double precision,
  remark                   text,
  item_count               integer,
  status                   location_status NOT NULL,
  system                   boolean NOT NULL DEFAULT false,
  location                 jsonb,           -- LocationDocument (row,column,level,bin,names)
  function                 zone_function NOT NULL,
  is_used_capacity_by_ton  boolean,
  is_used_capacity_by_uoms boolean,
  capacity_by_uoms         jsonb,           -- CapacityByUOM[] (config; loaded/saved whole, not queried per-UOM)
  customer                 jsonb,
  is_loaded                boolean NOT NULL DEFAULT false
);
CREATE UNIQUE INDEX uq_locations_code ON warehouse_locations (org_id, code) WHERE deleted_at IS NULL;
CREATE INDEX ix_locations_zone ON warehouse_locations (org_id, zone_id);

-- warehouse_location_items (WarehouseLocationItem[]; promoted from warehouse_locations.items jsonb; updated by inventory job)
CREATE TABLE warehouse_location_items (
  id text PRIMARY KEY, org_id text NOT NULL, location_id text NOT NULL,
  inventory_id text NOT NULL, item_code text NOT NULL, quantity numeric NOT NULL
);
CREATE INDEX ix_location_items_parent ON warehouse_location_items (org_id, location_id);
CREATE INDEX ix_location_items_inventory ON warehouse_location_items (org_id, inventory_id);

-- points (geo) — plain lat/lon for MVP (no PostGIS extension dependency)
CREATE TABLE points (
  <base columns>,
  customer  jsonb,
  address   jsonb,
  latitude  double precision,
  longitude double precision,
  contact   jsonb,
  iata_code text
);
-- If server-side spatial queries (radius/nearest/within) are later required,
-- introduce PostGIS geography(Point,4326)+GiST in a follow-up expand migration.

-- attachments (shared; polymorphic — any entity owns rows via ref_id+ref_type)
-- ref_type examples: 'inbound_order', 'receipt_note_item', 'outbound_order',
--   'adjust_request', 'transfer_request', 'partner_cert',
--   'checking_driver', 'checking_security'
CREATE TABLE attachments (
  id            text PRIMARY KEY,
  org_id        text NOT NULL,
  ref_id        text NOT NULL,
  ref_type      text NOT NULL,
  seq           int  NOT NULL DEFAULT 0,
  code          text,
  name          text NOT NULL,
  image_url     text NOT NULL,
  type          text,
  extension     text,
  is_cover      boolean NOT NULL DEFAULT false,
  uid           text,
  created_at    timestamptz NOT NULL DEFAULT now(),
  created_by_id text
);
CREATE INDEX ix_attachments_ref ON attachments (org_id, ref_id, ref_type);

-- counters (internal, no API) — mints `code` values
CREATE TABLE counters (
  org_id        text NOT NULL,
  name             text NOT NULL,
  prefix           text,
  format           text,
  starting_counter integer NOT NULL,
  current_counter  integer NOT NULL,
  current_date     text,
  PRIMARY KEY (org_id, name)
);
```
> **warehouse / user / role / company** = NO table (IAM/OMS/Platform projection). `warehouse` = `org_id`.

### 1.3 API contract
```proto
// product.proto
service ProductService {
  rpc ExportProducts(ListProductRequest) returns (ExportResponse);          // ITEM_ACCESS
  rpc ListProducts(ListProductRequest) returns (ListProductsResponse);      // ITEM_ACCESS
  rpc GetProduct(GetByIdRequest) returns (ProductResponse);                 // ITEM_ACCESS
  rpc GetProductByDetail(ProductDetailFilter) returns (ProductResponse);    // ITEM_ACCESS {code?,barcode?}
  rpc MobileGetProductByDetail(ProductDetailFilter) returns (ProductResponse); // ITEM_ACCESS
}
// product_group.proto  (all []=auth-only)
service ProductGroupService {
  rpc CreateProductGroup(ProductGroupInput) returns (ProductGroupResponse);
  rpc UpdateProductGroup(UpdateProductGroupInput) returns (ProductGroupResponse);
  rpc ListProductGroups(ListProductGroupRequest) returns (ListProductGroupsResponse);
  rpc AllProductGroups(ListProductGroupRequest) returns (ProductGroupsResponse);
  rpc GetProductGroup(GetByIdRequest) returns (ProductGroupResponse);
  rpc DeleteProductGroup(GetByIdRequest) returns (BoolResponse);
}
// partner.proto
service PartnerService {
  rpc CreatePartner(PartnerInput) returns (PartnerResponse);                // PARTNER_CREATE
  rpc UpdatePartner(UpdatePartnerInput) returns (PartnerResponse);          // PARTNER_UPDATE
  rpc ListPartners(ListPartnerRequest) returns (ListPartnersResponse);      // PARTNER_ACCESS
  rpc GetPartner(GetByIdRequest) returns (PartnerResponse);                 // PARTNER_ACCESS
  rpc DeletePartner(GetByIdRequest) returns (BoolResponse);                 // PARTNER_DELETE
  rpc MobileListPartners(ListPartnerRequest) returns (ListPartnersResponse);// PARTNER_ACCESS
}
// label.proto  (all []=auth-only)
service LabelService {
  rpc CreateLabel(LabelInput) returns (LabelResponse);
  rpc ListLabels(ListLabelRequest) returns (ListLabelsResponse);
  rpc GetLabel(GetByIdRequest) returns (LabelResponse);
  rpc UpdateLabel(UpdateLabelInput) returns (LabelResponse);
  rpc DeleteLabel(GetByIdRequest) returns (LabelDeleteResponse);
}
// warehouse_zone.proto
service WarehouseZoneService {
  rpc CreateZone(ZoneInput) returns (ZoneResponse);                         // LOCATION_CREATE
  rpc ListZones(ListZoneRequest) returns (ListZonesResponse);               // LOCATION_ACCESS
  rpc GetZone(GetByIdRequest) returns (ZoneResponse);                       // LOCATION_ACCESS
  rpc UpdateZone(UpdateZoneInput) returns (ZoneResponse);                   // LOCATION_UPDATE
  rpc DeleteZone(GetByIdRequest) returns (BoolResponse);                    // LOCATION_DELETE (cascades)
  rpc ListRecommendPicklist(ListZonePicklistRecommendRequest) returns (ListZoneRecommendResponse); // LOCATION_ACCESS
  rpc ListRecommendPutAway(ListZonePutAwayRecommendRequest) returns (ListZoneRecommendResponse);   // LOCATION_ACCESS
  rpc AddRow(AddRowInput) returns (LocationsResponse);                      // []
  rpc AddColumn(AddColumnInput) returns (LocationsResponse);               // []
  rpc AddLevel(AddLevelInput) returns (LocationsResponse);                 // []
  rpc RenameRow(RenameRowInput) returns (LocationsResponse);              // []
  rpc RenameFloorColumn(RenameColInput) returns (LocationsResponse);      // []
  rpc RenameRackColumn(RenameColInput) returns (LocationsResponse);       // []
  rpc RenameLevel(RenameLevelInput) returns (LocationsResponse);          // []
}
// warehouse_location.proto
service WarehouseLocationService {
  rpc CreateLocation(LocationInput) returns (LocationResponse);                  // LOCATION_CREATE
  rpc ListLocations(ListLocationRequest) returns (ListLocationsResponse);        // LOCATION_ACCESS
  rpc ListRecommend(ListLocationRecommendRequest) returns (ListLocationsRecommendResponse); // LOCATION_ACCESS
  rpc RecommendPicklist(RecommendPicklistLocationRequest) returns (RecommendPicklistLocationResponse); // LOCATION_ACCESS
  rpc AllLocations(ListLocationRequest) returns (LocationsResponse);             // LOCATION_ACCESS (needs zone)
  rpc GetLocation(GetByIdRequest) returns (LocationResponse);                    // LOCATION_ACCESS
  rpc GetLocationItems(LocationItemsRequest) returns (ItemsByLocationResponse);  // LOCATION_ACCESS
  rpc UpdateLocation(UpdateLocationInput) returns (LocationResponse);            // LOCATION_UPDATE
  rpc DeleteLocation(GetByIdRequest) returns (ItemDeletedResponse);              // LOCATION_DELETE
  rpc AllLocationDetails(ListLocationRequest) returns (LocationDetailsResponse); // LOCATION_ACCESS
  rpc MobileGetLocationByNo(LocationNoRequest) returns (LocationResponse);       // LOCATION_ACCESS
  rpc MobileListLocations(ListLocationRequest) returns (ListLocationsResponse);  // LOCATION_ACCESS
  rpc MobileListRecommend(ListLocationRecommendRequest) returns (ListLocationsRecommendResponse); // LOCATION_ACCESS
  rpc MobileAllLocations(ListLocationRequest) returns (LocationsResponse);       // LOCATION_ACCESS
  rpc MobileGetLocationItems(LocationItemsRequest) returns (ItemsByLocationResponse); // LOCATION_ACCESS
}
// warehouse.proto (no table; IAM project projection)
service WarehouseService {
  rpc AllWarehouses(Empty) returns (WarehousesForUserResponse);            // [] @IsCheckTenant(false)
}
// storage.proto (no table; S3 presign)
service StorageService {
  rpc CreateStorageLink(CreateStorageLinkInput) returns (CreateStorageLinkResponse); // []
}
```

---

## 2. Inventory & Stock Control

### 2.1 Enums
```sql
CREATE TYPE inventory_trans_type AS ENUM (
  'TRANSFER_IN','TRANSFER_OUT','PICK','PUT','INBOUND_IN','INBOUND_OUT',
  'PACKING_IN','PACKING_OUT','OUTBOUND_IN','OUTBOUND_OUT','ADJUST_IN','ADJUST_OUT');
CREATE TYPE adjust_reason       AS ENUM ('GOODS_NOT_FOUND','SERIOUS_DAMAGE','DATA_ENTRY_ERROR','LIQUIDATION','OTHER');
CREATE TYPE unit_load_status    AS ENUM ('LOADED','EMPTY');
```

### 2.2 DDL
```sql
-- inventories (current stock balance master)
CREATE TABLE inventories (
  <base columns>,
  item_received_date  timestamptz,
  batch_no            text,
  customer_id         text,
  customer_code         text,
  item_code             text,
  item_package_hu     jsonb,            -- Metadata
  item_name           text,
  item_production_date timestamptz,
  item_expiry_date    timestamptz,
  quantity            numeric NOT NULL DEFAULT 0 CHECK (quantity >= 0),
  ref_id              text,
  ref_code              text,
  lot_no              text,
  volume              numeric,
  weight              numeric
);
CREATE INDEX ix_inventories_item ON inventories (org_id, item_code, (item_package_hu->>'id'));

-- inventory_trans (immutable ledger; signed deltas)
CREATE TABLE inventory_trans (
  <base columns>,
  inventory_id        text,
  weight              numeric,
  volume              numeric,
  item_received_date  timestamptz,
  batch_no            text,
  customer_id         text,
  customer_code         text,
  item_code             text,
  item_package_hu     jsonb,
  item_production_date timestamptz,
  item_expiry_date    timestamptz,
  location_id         text,
  location_code         text,
  quantity            numeric NOT NULL,   -- signed
  type                inventory_trans_type NOT NULL,
  ref_id              text,
  ref_code              text,
  transaction_id      text NOT NULL,      -- idempotency key
  rfids               text[],
  pick_package_hu_id  text,
  pick_quantity       numeric,
  lot_no              text
);
CREATE UNIQUE INDEX uq_inv_trans_txid ON inventory_trans (org_id, transaction_id);
CREATE INDEX ix_inv_trans_item ON inventory_trans (org_id, item_code);
CREATE INDEX ix_inv_trans_inventory ON inventory_trans (org_id, inventory_id);

-- inventory_period (daily closing snapshot, upsert once/day)
CREATE TABLE inventory_period (
  <base columns>,
  start_period      timestamptz,
  end_period        timestamptz,
  customer_id       text,
  customer_code       text,
  item_code           text,
  item_package_hu   jsonb,
  period            text,                 -- YYYYMMDD
  import_in_period  numeric,
  export_in_period  numeric,
  start_stock       numeric,
  end_stock         numeric,
  locations         jsonb                   -- InventoryPeriodLocation[] (daily snapshot; written once, read whole)
);
CREATE UNIQUE INDEX uq_inv_period ON inventory_period (org_id, item_code, (item_package_hu->>'id'), period);
-- NOTE: locations kept as JSONB (point-in-time snapshot, no per-location query/mutation).

-- adjust_requests + child items
CREATE TABLE adjust_requests (
  <base columns>,
  code   text,
  remark text
);
CREATE UNIQUE INDEX uq_adjust_code ON adjust_requests (org_id, code) WHERE deleted_at IS NULL;
CREATE TABLE adjust_request_items (
  id text PRIMARY KEY, org_id text NOT NULL, adjust_request_id text NOT NULL, seq int NOT NULL,
  code text NOT NULL, name text, sku text, package_hu jsonb NOT NULL, location jsonb NOT NULL,
  system_quantity numeric, cbm numeric, adjust_type inventory_trans_type NOT NULL,
  adjust_quantity numeric NOT NULL, final_quantity numeric, reason adjust_reason NOT NULL,
  remark text, adjust_expiry_date timestamptz, inventory_id text NOT NULL
);
CREATE INDEX ix_adjust_items_parent ON adjust_request_items (org_id, adjust_request_id);

-- transfer_requests + child items (promoted from items jsonb; source is schema-less Mixed)
CREATE TABLE transfer_requests (
  <base columns>,
  code   text,
  remark text
);
CREATE UNIQUE INDEX uq_transfer_code ON transfer_requests (org_id, code) WHERE deleted_at IS NULL;
CREATE TABLE transfer_request_items (
  id text PRIMARY KEY, org_id text NOT NULL, transfer_request_id text NOT NULL, seq int NOT NULL,
  item_code text, name text, sku text, uom jsonb, package_hu jsonb, quantity numeric,
  from_location jsonb, to_location jsonb, inventory_id text,
  data jsonb                               -- overflow for source Mixed fields not modeled relationally
);
CREATE INDEX ix_transfer_items_parent ON transfer_request_items (org_id, transfer_request_id);

-- unit_loads + child items
CREATE TABLE unit_loads (
  <base columns>,
  code             text, name text, prefix text, system boolean,
  status         unit_load_status,
  outbound_order jsonb,
  items          jsonb                       -- UnitLoadItem[] (loaded/saved whole; no per-item endpoint)
);
CREATE UNIQUE INDEX uq_unit_load_code ON unit_loads (org_id, code) WHERE deleted_at IS NULL;
```

### 2.3 Ledger rules (in inventory usecase, inside one `transaction.WithTx`)
- `enrichInventoryTrans`: negate qty/volume/weight for `PICK,TRANSFER_OUT,ADJUST_OUT,INBOUND_OUT,OUTBOUND_OUT,PACKING_OUT`; positive otherwise.
- `allowCreateInventory`: only `INBOUND_IN` inserts a new `inventories` row.
- `allowIncreaseInventory`: only `OUTBOUND_OUT,ADJUST_IN,ADJUST_OUT` `$inc` the balance; reject if result `< 0`.
- Each command writes one `inventory_trans` (unique `transaction_id`, swallow conflict) + updates `warehouse_locations.items`.

### 2.4 API contract
```proto
// inventory.proto (all []=auth-only; read/calc only)
service InventoryService {
  rpc WaitingImport(ItemsRequest) returns (InventoryWaitingImportResponse);
  rpc WaitingExport(ItemsRequest) returns (InventoryWaitingExportResponse);
  rpc AtPoint(ItemsRequest) returns (InventoryAtPointResponse);
  rpc Total(ItemsRequest) returns (InventoryTotalResponse);
  rpc TransferRequestStock(ListInventoryTransferRequest) returns (InventoryTransferResponse);
  rpc AdjustRequestStock(ListInventoryAdjustRequest) returns (InventoryAdjustResponse);
  rpc RecommendPickup(RecommendPickupRequest) returns (RecommendPickupResponse);
  rpc RecommendPutawayByZone(RecommendPutawayByZoneRequest) returns (PutAwayRecommendByZoneResponse);
  rpc RecommendPicklistByZone(RecommendPicklistByZoneRequest) returns (PicklistRecommendByZoneResponse);
  rpc MobileAtPoint(ItemsRequest) returns (InventoryAtPointResponse);
  rpc MobileTotal(ItemsRequest) returns (InventoryTotalResponse);
  rpc MobileTransferRequestStock(ListStockRequest) returns (InventoryTransferResponse);
  rpc MobileAdjustRequestStock(ListStockRequest) returns (InventoryAdjustResponse);
  rpc MobileRecommendPickup(RecommendPickupRequest) returns (RecommendPickupResponse);
}
// adjust_request.proto
service AdjustRequestService {
  rpc CreateAdjustRequest(AdjustRequestInput) returns (AdjustRequestResponse);   // STOCKADJUSTMENT_CREATE
  rpc ListAdjustRequests(ListAdjustRequest) returns (ListAdjustRequestsResponse);// STOCKADJUSTMENT_ACCESS
  rpc GetAdjustRequest(GetByIdRequest) returns (AdjustRequestResponse);          // STOCKADJUSTMENT_ACCESS
}
// transfer_request.proto
service TransferRequestService {
  rpc CreateTransferRequest(TransferRequestInput) returns (TransferRequestResponse);     // STOCKTRANSFER_CREATE
  rpc ListTransferRequests(ListTransferRequest) returns (ListTransferRequestsResponse);  // STOCKTRANSFER_ACCESS
  rpc GetTransferRequest(GetByIdRequest) returns (TransferRequestDetailResponse);        // STOCKTRANSFER_ACCESS
  rpc MobileCreateTransferRequest(TransferRequestInput) returns (TransferRequestResponse);// SETTINGS_CREATE (note)
  rpc MobileListTransferRequests(ListTransferRequest) returns (ListTransferRequestsResponse); // STOCKTRANSFER_ACCESS
  rpc MobileGetTransferRequest(GetByIdRequest) returns (TransferRequestDetailResponse);  // STOCKTRANSFER_ACCESS
}
// unit_load.proto (all auth-only)
service UnitLoadService {
  rpc CreateUnitLoads(CreateUnitLoadsInput) returns (UnitLoadsResponse);
  rpc UpdateUnitLoad(EditUnitLoadInput) returns (UnitLoadResponse);   // deprecated
  rpc GetUnitLoad(GetByIdRequest) returns (UnitLoadResponse);
  rpc ListUnitLoads(ListUnitLoadRequest) returns (ListUnitLoadsResponse);
  rpc DeleteUnitLoad(GetByIdRequest) returns (BoolResponse);
  rpc MobileSearchFirst(SearchFirstInput) returns (UnitLoadResponse);
  rpc MobileAllUnitLoads(ListUnitLoadMobileRequest) returns (UnitLoadsResponse);
}
// point.proto (all []=auth-only)
service PointService {
  rpc CreatePoint(PointInput) returns (PointResponse);
  rpc ListPoints(ListPointRequest) returns (ListPointsResponse);
  rpc GetPoint(GetByIdRequest) returns (PointResponse);
  rpc UpdatePoint(UpdatePointInput) returns (PointResponse);
  rpc DeletePoint(GetByIdRequest) returns (PointDeleteResponse);
}
```

---

## 3. Inbound

### 3.1 Enums
```sql
CREATE TYPE wms_status_inbound  AS ENUM ('DRAFT','NEW','RECEIVING','RECEIVED','IN_PROGRESS','COMPLETED','CANCELLED','ACCEPTED');
CREATE TYPE quality_control     AS ENUM ('FULL_RECEIVED','FULL_RECEIVED_DAMAGED','INSUFFICIENT','INSUFFICIENT_DAMAGED','RETURN_ALL','RETURN_DAMAGED');
CREATE TYPE order_source        AS ENUM ('WMS','OMS');
CREATE TYPE receipt_note_status AS ENUM ('NEW','IN_PROGRESS','COMPLETED','CANCELLED');
CREATE TYPE put_away_status     AS ENUM ('NEW','IN_PROGRESS','COMPLETED');
CREATE TYPE checking_status     AS ENUM ('DRAFT','NEW','CHECKED_IN','CHECKED_OUT','CLOSED');
CREATE TYPE checking_purpose    AS ENUM ('INBOUND','OUTBOUND');
CREATE TYPE checking_issue_case AS ENUM ('NOT_QUALIFIED','NOT_ENOUGH_DOCUMENTS','REFUND_ALL_GOODS');
```

### 3.2 DDL
```sql
-- inbound_orders + child items
CREATE TABLE inbound_orders (
  <base columns>,
  code text NOT NULL, warehouse_code text NOT NULL,
  warehouse jsonb NOT NULL, transporter jsonb NOT NULL, transportation jsonb NOT NULL,
  general jsonb NOT NULL, total_count jsonb,
  total_gross_weight numeric, total_volume numeric, total_value numeric,
  remark text, wms_status wms_status_inbound NOT NULL, qc_status quality_control,
  source order_source NOT NULL, ref_oms jsonb, allow_create_receipt_note boolean DEFAULT true
);
CREATE UNIQUE INDEX uq_inbound_code ON inbound_orders (org_id, code) WHERE deleted_at IS NULL;
CREATE TABLE inbound_order_items (
  id text PRIMARY KEY, org_id text NOT NULL, inbound_order_id text NOT NULL, seq int NOT NULL,
  batch_no text, code text, name text, sku text, barcode text, uom jsonb, package_hu jsonb,
  item_count numeric, unit_value numeric, total_value numeric, gross_weight numeric, volume numeric,
  production_date timestamptz, shelf_life int, expiry_date timestamptz, product_dimension jsonb,
  product_type jsonb, measure jsonb
);
CREATE INDEX ix_inbound_items_parent ON inbound_order_items (org_id, inbound_order_id);

-- receipt_notes + child items
CREATE TABLE receipt_notes (
  <base columns>,
  code text NOT NULL, lot_no text, inbound_order jsonb NOT NULL, inbound_orders jsonb, -- deprecated array
  inbound_location jsonb NOT NULL, status receipt_note_status NOT NULL, general jsonb NOT NULL,
  put_away_auto_create boolean DEFAULT false, is_allow_create_put_away boolean DEFAULT false,
  reject_reason text, completed_at timestamptz, locked boolean DEFAULT false
);
CREATE UNIQUE INDEX uq_receipt_code ON receipt_notes (org_id, code) WHERE deleted_at IS NULL;
CREATE TABLE receipt_note_items (
  id text PRIMARY KEY, org_id text NOT NULL, receipt_note_id text NOT NULL, seq int NOT NULL,
  code text NOT NULL, name text, sku text, uom jsonb, quantity numeric, actual_quantity numeric,
  gross_weight numeric, net_weight numeric, expiry_date timestamptz, production_date timestamptz,
  serial text, batch_no text, volume numeric, package_hu jsonb, measure jsonb, product_dimension jsonb,
  rfids text[], inventory_id text, barcode text
);
CREATE INDEX ix_receipt_items_parent ON receipt_note_items (org_id, receipt_note_id);

-- receipt_issues (no line items)
CREATE TABLE receipt_issues (
  <base columns>,
  receipt jsonb, item jsonb NOT NULL, "order" jsonb NOT NULL,
  sku text NOT NULL, quantity numeric NOT NULL, note text
);
CREATE INDEX ix_receipt_issues_order ON receipt_issues (org_id, ("order"->>'id'));

-- put_away_notes + child items
CREATE TABLE put_away_notes (
  <base columns>,
  code text NOT NULL, status put_away_status NOT NULL, inbound_location jsonb,
  general jsonb NOT NULL, receipts jsonb, -- deprecated grouping
  start_date timestamptz, completed_at timestamptz, is_dispatch boolean DEFAULT false
);
CREATE UNIQUE INDEX uq_putaway_code ON put_away_notes (org_id, code) WHERE deleted_at IS NULL;
CREATE TABLE put_away_items (
  id text PRIMARY KEY, org_id text NOT NULL, put_away_note_id text NOT NULL, seq int NOT NULL,
  code text, name text, sku text, quantity numeric,
  uom jsonb, expiry_date timestamptz,
  production_date timestamptz, serial text, volume numeric, gross_weight numeric, package_hu jsonb,
  measure jsonb, product_dimension jsonb, customer jsonb, rfids text[], inventory_id text,
  receipt_id text, receipt_code text, inbound_id text, inbound_code text
);
CREATE INDEX ix_putaway_items_parent ON put_away_items (org_id, put_away_note_id);

-- put_away_item_locations (PutAwayItemLocation[]; promoted from put_away_items.locations + planning_locations jsonb)
CREATE TABLE put_away_item_locations (
  id text PRIMARY KEY, org_id text NOT NULL, put_away_item_id text NOT NULL,
  location_id text NOT NULL, location_code text NOT NULL, name text, quantity numeric NOT NULL,
  is_planning boolean NOT NULL DEFAULT false
);
CREATE INDEX ix_putaway_item_locs_parent ON put_away_item_locations (org_id, put_away_item_id);

-- checkings (gate control; created via public unauth endpoint)
CREATE TABLE checkings (
  <base columns>,
  code text NOT NULL, status checking_status NOT NULL, purpose checking_purpose NOT NULL,
  registered_at timestamptz, driver_name text, driver_phone text, license_plate text,
  issue_case checking_issue_case, dock text, order_code text, customer text,
  checked_in_at timestamptz, checked_out_at timestamptz,
  registered_by jsonb
);
CREATE UNIQUE INDEX uq_checking_code ON checkings (org_id, code) WHERE deleted_at IS NULL;
```

### 3.3 API contract
```proto
// inbound_order.proto
service InboundOrderService {
  rpc ListInboundOrders(ListInboundRequest) returns (ListInboundOrdersResponse); // INBOUNDORDER_ACCESS
  rpc ExportInboundOrders(ListInboundRequest) returns (ExportResponse);          // INBOUNDORDER_EXPORT
  rpc CountInboundOrders(Empty) returns (StatusCountResponse);                   // INBOUNDORDER_ACCESS
  rpc FilteringOptions(Empty) returns (InboundFilterOptionResponse);             // INBOUNDORDER_ACCESS
  rpc GetInboundOrder(GetByIdRequest) returns (InboundOrderResponse);            // INBOUNDORDER_ACCESS
  rpc GetInboundOrderDetail(GetByIdRequest) returns (InboundOrderResponse);      // INBOUNDORDER_ACCESS
  rpc GetActivities(GetByIdRequest) returns (InboundActivitiesResponse);         // INBOUNDORDER_ACCESS
  rpc GetTracking(GetByIdRequest) returns (ActivitiesResponse);                  // INBOUNDORDER_ACCESS
  rpc AcceptInboundOrder(GetByIdRequest) returns (InboundOrderResponse);         // INBOUNDORDER_UPDATE
  rpc CancelInboundOrder(GetByIdRequest) returns (InboundOrderResponse);         // INBOUNDORDER_UPDATE
  rpc CompleteInboundOrder(QuantityControlInput) returns (InboundOrderResponse); // INBOUNDORDER_UPDATE
  // mobile variants: MobileList, MobileListForReceipt, MobileCount, MobileFilteringOptions,
  // MobileGet, MobileGetDetail, MobileAccept, MobileCancel, MobileComplete (no qc body)
}
// receipt_note.proto
service ReceiptNoteService {
  rpc CreateReceiptNote(DraftReceiptNIssueInput) returns (ReceiptNoteResponse);  // RECEIPT_CREATE
  rpc CreateCompleteReceiptNote(CreateReceiptNIssueInput) returns (ReceiptNoteResponse); // RECEIPT_CREATE
  rpc UpdateReceiptNote(UpdateReceiptNoteInput) returns (ReceiptNoteResponse);   // RECEIPT_UPDATE
  rpc CompleteReceiptNote(CompleteReceiptInput) returns (ReceiptNoteResponse);   // RECEIPT_UPDATE
  rpc AllReceiptNotes(ListAllReceiptRequest) returns (ReceiptNotesResponse);     // RECEIPT_ACCESS
  rpc GetReceiptNote(GetByIdRequest) returns (ReceiptNoteResponse);              // RECEIPT_ACCESS
  rpc GetReceiptNoteDetail(GetByIdRequest) returns (ReceiptNoteDetailResponse);  // RECEIPT_ACCESS
  rpc CalcRemain(ListAllReceiptFilter) returns (ReceiptNoteItemsResponse);       // RECEIPT_ACCESS
  rpc GetActivities(GetByIdRequest) returns (ReceiptActivitiesResponse);         // RECEIPT_ACCESS
  rpc ImportReceiptNotes(ListReceiptNoteImportRequest) returns (ReceiptNotesResponse); // RECEIPT_ACCESS
  rpc ExportReceiptNotes(ListReceiptRequest) returns (ExportResponse);           // RECEIPT_ACCESS+EXPORT
  rpc FilteringOptions(Empty) returns (ReceiptFilterOptionResponse);             // RECEIPT_ACCESS
  rpc DeleteReceiptNote(GetByIdRequest) returns (BoolResponse);                  // RECEIPT_UPDATE
  // mobile: MobileCreate, MobileCreateFromOrder, MobileUpdate, MobileUpdateItem, MobileCreateComplete,
  // MobileComplete, MobileAll, MobileCalcRemain, MobileList, MobileGet, MobileGetDetail, MobileCount, MobileDelete
}
// receipt_issue.proto (all []=auth-only)
service ReceiptIssueService {
  rpc CreateReceiptIssue(ReceiptIssueInput) returns (ReceiptIssueResponse);
  rpc UpdateReceiptIssue(UpdateReceiptIssueInput) returns (ReceiptIssueResponse);
  rpc GetReceiptIssue(GetByIdRequest) returns (ReceiptIssueResponse);
  rpc AllReceiptIssues(ListAllReceiptIssuesRequest) returns (ReceiptIssuesResponse);
  rpc GetReceiptIssues(ReceiptIssueFilter) returns (ReceiptIssuesResponse);
  // mobile mirror 1:1: MobileCreate/MobileUpdate/MobileGet/MobileAll/MobileGetIssues
}
// put_away.proto
service PutAwayService {
  rpc CreatePutAway(CreatePutAwayInput) returns (PutAwayResponse);              // PUTAWAY_ACCESS
  rpc ListPutAway(ListPutAwayRequest) returns (ListPutAwayResponse);           // PUTAWAY_ACCESS
  rpc GetPutAway(GetByIdRequest) returns (PutAwayResponse);                    // PUTAWAY_ACCESS
  rpc UpdatePutAway(UpdatePutAwayInput) returns (PutAwayResponse);             // PUTAWAY_UPDATE
  rpc UpdatePutAwayItems(UpdatePutAwayItemInput) returns (PutAwayResponse);    // PUTAWAY_UPDATE
  rpc RemoveLocation(RemovePutAwayLocationInput) returns (PutAwayResponse);    // PUTAWAY_UPDATE
  rpc RemovePlanning(RemovePutAwayLocationInput) returns (PutAwayResponse);    // PUTAWAY_UPDATE
  rpc StartPutAway(PutAwayGeneralInput) returns (PutAwayResponse);             // PUTAWAY_UPDATE
  rpc CompletePutAway(GetByIdRequest) returns (PutAwayResponse);               // PUTAWAY_UPDATE
  rpc SendPutAway(GetByIdRequest) returns (PutAwayResponse);                   // []
  rpc CountPutAway(Empty) returns (StatusCountResponse);                       // PUTAWAY_ACCESS
  rpc GetActivities(GetByIdRequest) returns (PutAwayActivitiesResponse);       // PUTAWAY_ACCESS
  rpc FilteringOptions(Empty) returns (PutAwayFilterOptionResponse);           // PUTAWAY_ACCESS
  rpc ExportPutAway(ListPutAwayRequest) returns (ExportResponse);              // PUTAWAY_EXPORT
  // mobile: MobileGet, MobileCalcRemain, MobileProcessed, MobileItemsAtLocation, MobileItemsPlanning,
  // MobileUpdateItems, MobileRemoveItem, MobileStart, MobileComplete, MobileAll, MobileCount
}
// checking.proto
service CheckingService {
  rpc ListCheckings(ListCheckingsRequest) returns (ListCheckingsResponse);   // PartnerAuth
  rpc GetChecking(GetByIdRequest) returns (CheckingResponse);                // PartnerAuth
  rpc CheckIn(CheckInInput) returns (CheckingResponse);                      // PartnerAuth
  rpc CheckOut(CheckOutInput) returns (CheckingResponse);                    // PartnerAuth
  rpc Counting(Empty) returns (StatusCountResponse);                         // PartnerAuth
  // mobile: MobileRegistration, MobileGet, MobileCheckIn, MobileCheckOut, MobileClose, MobileList, MobileCounting
  rpc PublicCreateChecking(CreateCheckingInput) returns (CheckingResponse);  // PUBLIC + reCAPTCHA
  rpc PublicGetChecking(PublicCheckingRequest) returns (CheckingResponse);   // PUBLIC
}
```

---

## 4. Outbound

### 4.1 Enums
```sql
CREATE TYPE wms_status_outbound  AS ENUM ('DRAFT','NEW','ACCEPTED','PICKING','PICKED','PACKING','PACKED','COMPLETED','CANCELLED','HANDOVER');
CREATE TYPE order_type           AS ENUM ('B2B','B2C','B2B_BATCH');
CREATE TYPE order_priority       AS ENUM ('URGENT','HIGH','NORMAL');
CREATE TYPE order_destination    AS ENUM ('WAREHOUSE','CUSTOMER');
CREATE TYPE transportation_type  AS ENUM ('WAREFLEX','THIRD_PARTY_LOGISTIC','SELF_DELIVERY');
CREATE TYPE third_party_logistic AS ENUM ('GHN','LALAMOVE','GHTK','NINJA_VAN','AHAMOVE');
CREATE TYPE batch_order_status   AS ENUM ('NEW','ACCEPTED','IN_PROGRESS','COMPLETED');
CREATE TYPE picklist_status      AS ENUM ('NEW','IN_PROGRESS','COMPLETED','CANCELLED');
CREATE TYPE packing_status       AS ENUM ('NEW','IN_PROGRESS','COMPLETED');
CREATE TYPE delivery_note_status AS ENUM ('WAITING_FOR_DELIVER','DELIVERED');
```

### 4.2 DDL
```sql
-- outbound_orders + child items
CREATE TABLE outbound_orders (
  <base columns>,
  warehouse_code text NOT NULL, code text NOT NULL, general jsonb NOT NULL,
  total_count jsonb, total_gross_weight numeric, total_value numeric, total_volume numeric,
  remark text, wms_status wms_status_outbound, ref_oms jsonb, source order_source DEFAULT 'WMS',
  allow_create_picklist boolean DEFAULT false, outbound_location jsonb, type order_type,
  priority order_priority, priority_number numeric, note text, transportation jsonb,
  total_cod numeric, "from" jsonb, "to" jsonb, eta timestamptz, etd timestamptz, customer jsonb,
  picklist_id text, picklist_no text, batch_order jsonb, batch_order_id text
);
CREATE UNIQUE INDEX uq_outbound_code ON outbound_orders (org_id, code) WHERE deleted_at IS NULL;
CREATE INDEX ix_outbound_batch ON outbound_orders (org_id, batch_order_id);
CREATE TABLE outbound_order_items (
  id text PRIMARY KEY, org_id text NOT NULL, outbound_order_id text NOT NULL, seq int NOT NULL,
  outbound_method outbound_method, code text, name text, sku text, barcode text, uom jsonb, package_hu jsonb,
  item_count numeric, unit_value numeric, total_value numeric, gross_weight numeric, volume numeric,
  production_date timestamptz, shelf_life int, expiry_date timestamptz, product_dimension jsonb,
  product_type jsonb, measure jsonb
);

-- batch_orders + child items  (NOTE: NO unique code)
CREATE TABLE batch_orders (
  <base columns>,
  code text NOT NULL, warehouse_code text NOT NULL, status batch_order_status NOT NULL,
  total_gross_weight numeric, total_volume numeric, total_value numeric, total_count jsonb,
  "from" jsonb, "to" jsonb, eta timestamptz, etd timestamptz, ref_oms jsonb, type order_type,
  priority order_priority, priority_number numeric, note text, customer jsonb,
  order_count int, is_allowed_create_order boolean, transportation jsonb, total_sku numeric
);
CREATE INDEX ix_batch_code ON batch_orders (org_id, code);   -- non-unique by design
CREATE TABLE batch_order_items ( -- same cols as outbound_order_items + remaining_item numeric
  id text PRIMARY KEY, org_id text NOT NULL, batch_order_id text NOT NULL, seq int NOT NULL,
  outbound_method outbound_method, code text, name text, sku text, barcode text, uom jsonb, package_hu jsonb,
  item_count numeric, unit_value numeric, total_value numeric, gross_weight numeric, volume numeric,
  production_date timestamptz, shelf_life int, expiry_date timestamptz, product_dimension jsonb,
  product_type jsonb, measure jsonb, remaining_item numeric
);

-- picklists: header + promoted child tables (outbound-order grouping → items → item locations)
CREATE TABLE picklists (
  <base columns>,
  assignee jsonb, total_count jsonb, start_date timestamptz, end_date timestamptz,
  packing_location jsonb, code text NOT NULL, status picklist_status NOT NULL,
  is_allow_create_delivery_note boolean DEFAULT true, is_dispatch boolean DEFAULT false
);
CREATE UNIQUE INDEX uq_picklist_code ON picklists (org_id, code) WHERE deleted_at IS NULL;
-- picklist_outbound_orders (PicklistOutboundOrder[] grouping; promoted from picklists.outbound_orders jsonb)
CREATE TABLE picklist_outbound_orders (
  id text PRIMARY KEY, org_id text NOT NULL, picklist_id text NOT NULL, seq int NOT NULL,
  outbound_order_id text, outbound_order_code text, total_count jsonb
);
CREATE INDEX ix_picklist_oo_parent ON picklist_outbound_orders (org_id, picklist_id);
CREATE TABLE picklist_items (
  id text PRIMARY KEY, org_id text NOT NULL, picklist_id text NOT NULL,
  picklist_outbound_order_id text NOT NULL, seq int NOT NULL,
  code text, name text, sku text, barcode text, uom jsonb, package_hu jsonb,
  quantity numeric, picked_quantity numeric, inventory_id text
);
CREATE INDEX ix_picklist_items_parent ON picklist_items (org_id, picklist_id);

-- picklist_item_locations (PicklistItemLocation[]; promoted from picklist_items.locations jsonb)
CREATE TABLE picklist_item_locations (
  id text PRIMARY KEY, org_id text NOT NULL, picklist_item_id text NOT NULL,
  location_id text NOT NULL, location_code text NOT NULL, inventory_id text,
  quantity numeric NOT NULL, picked_quantity numeric
);
CREATE INDEX ix_picklist_item_locs_parent ON picklist_item_locations (org_id, picklist_item_id);

-- packings + child items
CREATE TABLE packings (
  <base columns>,
  type order_type, priority order_priority, note text, camera text, "from" jsonb, "to" jsonb,
  cod numeric, code text NOT NULL, status packing_status NOT NULL, video jsonb, outbound_order jsonb,
  assignee jsonb, label jsonb, shipping_partner text, eta timestamptz, etd timestamptz, outbound_location jsonb,
  items    jsonb                             -- PackingItem[] each with locations[] (set whole at Complete; not searched)
);
CREATE UNIQUE INDEX uq_packing_code ON packings (org_id, code) WHERE deleted_at IS NULL;
-- NOTE: items (+ per-item locations[]) kept as JSONB. CompletePacking rewrites the whole item set;
--       PACKING_IN/OUT inventory_trans are emitted by iterating items in memory inside the Complete usecase.

-- delivery_notes: header + JSONB grouping/items (read/print artifact; no per-item mutation)
CREATE TABLE delivery_notes (
  <base columns>,
  shipper_name text, shipper_phone text, code text NOT NULL, ref_code text,
  delivery_time timestamptz,
  status delivery_note_status, note text, customer jsonb, type order_type, shipping_carrier jsonb,
  delivery_date timestamptz,
  outbound_orders jsonb,                      -- DeliveryNoteOutboundOrder[] grouping (loaded/saved whole)
  items           jsonb                       -- DeliveryNoteItem[] each with locations[] (denormalized copy; read whole)
);
CREATE UNIQUE INDEX uq_delivery_code ON delivery_notes (org_id, code) WHERE deleted_at IS NULL;
-- NOTE: outbound_orders / items kept as JSONB — no independent search or per-item mutation endpoint.
```

### 4.3 API contract
```proto
// outbound_order.proto
service OutboundOrderService {
  rpc ExportOutboundOrders(ListOutboundRequest) returns (ExportResponse);       // OUTBOUNDORDER_EXPORT
  rpc ListOutboundOrders(ListOutboundRequest) returns (ListOutboundOrdersResponse); // OUTBOUNDORDER_ACCESS
  rpc GetOutboundOrder(GetByIdRequest) returns (OutboundOrderResponse);         // OUTBOUNDORDER_ACCESS
  rpc CountOutboundOrders(CountingByTypeRequest) returns (StatusCountResponse); // []
  rpc GetActivities(GetByIdRequest) returns (OutboundActivitiesResponse);       // OUTBOUNDORDER_ACCESS
  rpc FilteringOptions(Empty) returns (OutboundFilterOptionResponse);           // OUTBOUNDORDER_ACCESS
  rpc AcceptOutboundOrder(GetByIdRequest) returns (OutboundOrderResponse);      // OUTBOUNDORDER_UPDATE
  rpc CancelOutboundOrder(GetByIdRequest) returns (OutboundOrderResponse);      // OUTBOUNDORDER_UPDATE
  rpc AllOutboundOrders(ListAllOutboundRequest) returns (OutboundOrdersResponse); // []
  rpc ShippingCarriers(Empty) returns (ShippingCarrierFilterResponse);          // []
  rpc GetTracking(GetByIdRequest) returns (ActivitiesResponse);                 // OUTBOUNDORDER_ACCESS
  rpc CreateFromBatchOrder(CreateOrderFromBatchInput) returns (OutboundOrderResponse); // []
  rpc MobileGetOutboundOrder(GetByIdRequest) returns (OutboundOrderResponse);   // OUTBOUNDORDER_ACCESS
}
// batch_order.proto (all auth-only)
service BatchOrderService {
  rpc ListBatchOrders(ListBatchOrdersRequest) returns (ListBatchOrdersResponse);
  rpc GetBatchOrder(GetByIdRequest) returns (BatchOrderResponse);
  rpc CountBatchOrders(Empty) returns (StatusCountResponse);
  rpc AcceptBatchOrder(GetByIdRequest) returns (BatchOrderResponse);
  rpc GetBatchOrderOrders(GetByIdRequest) returns (OutboundOrdersResponse);
}
// picklist.proto
service PicklistService {
  rpc CreatePicklist(PicklistInput) returns (PicklistResponse);            // PICK_CREATE
  rpc ListPicklists(ListPicklistRequest) returns (ListPicklistsResponse); // PICK_ACCESS
  rpc AllPicklists(ListAllPicklistRequest) returns (PicklistsResponse);   // PICK_ACCESS
  rpc GetPicklist(GetByIdRequest) returns (PicklistResponse);             // PICK_ACCESS
  rpc GetPicklistDetail(GetByIdRequest) returns (PicklistResponse);       // []
  rpc StartPicklist(GetByIdRequest) returns (PicklistResponse);           // []
  rpc CompletePicklist(GetByIdRequest) returns (PicklistResponse);        // []
  rpc SendPicklist(GetByIdRequest) returns (PicklistResponse);            // []
  rpc OutboundPicked(OutboundPickedRequest) returns (PicklistResponse);   // []
  rpc UpdatePicklist(UpdatePicklistInput) returns (PicklistResponse);     // PICK_UPDATE
  rpc UpdateLocations(UpdatePicklistLocationInput) returns (PicklistResponse); // []
  rpc GetActivities(GetByIdRequest) returns (PicklistActivitiesResponse); // PICK_ACCESS
  rpc ExportPicklists(ListPicklistRequest) returns (ExportResponse);      // []
  rpc ImportPicklists(PicklistImportsInput) returns (PicklistsResponse);  // PICK_CREATE
  rpc CountPicklists(Empty) returns (StatusCountResponse);                // []
  rpc UpdateAssignees(UpdateAssigneeInput) returns (PicklistResponse);    // []
  // mobile: MobileList, MobileAll, MobileGet, MobileListItems, MobilePickItem, MobileCount,
  // MobileGetDetail, MobileRecommendPickup, MobileStart, MobileGetUnitLoad
}
// packing.proto
service PackingService {
  rpc CreatePacking(PackingCreatingInput) returns (PackingsResponse);       // PACK_CREATE
  rpc ListPackings(ListPackingRequest) returns (ListPackingsResponse);      // PACK_ACCESS
  rpc StartPacking(GetByIdRequest) returns (PackingResponse);               // PACK_UPDATE (in-progress)
  rpc CompletePacking(PackingCompletedInput) returns (PackingResponse);     // PACK_UPDATE
  rpc GetPacking(GetByIdRequest) returns (PackingResponse);                 // PACK_ACCESS
  rpc CountPackings(CountingByTypeRequest) returns (StatusCountResponse);   // PACK_ACCESS
}
// delivery_note.proto
service DeliveryNoteService {
  rpc CreateDeliveryNote(CreateDeliveryNoteInput) returns (DeliveryNoteResponse); // DELIVERY_CREATE
  rpc ExportDeliveryNotes(ListDeliveryRequest) returns (ExportResponse);          // DELIVERY_ACCESS
  rpc ListDeliveryNotes(ListDeliveryRequest) returns (ListDeliveryNotesResponse); // DELIVERY_ACCESS
  rpc GetDeliveryNote(GetByIdRequest) returns (DeliveryNoteResponse);             // DELIVERY_ACCESS
  rpc GetDeliveryNoteDetail(GetByIdRequest) returns (DeliveryNoteResponse);       // DELIVERY_ACCESS
  rpc UpdateDeliveryNote(DeliveryNoteUpdateInput) returns (DeliveryNoteResponse); // DELIVERY_UPDATE
  rpc GetActivities(GetByIdRequest) returns (DeliveryActivitiesResponse);         // DELIVERY_ACCESS
  rpc FilteringOptions(Empty) returns (DeliveryNoteFilterOptionResponse);         // DELIVERY_ACCESS
  rpc ConfirmDeliveryNote(ConfirmDeliveryNoteInput) returns (DeliveryNotesResponse); // DELIVERY_UPDATE
  rpc Counting(Empty) returns (StatusCountResponse);                              // DELIVERY_ACCESS
}
```

---

## 5. Admin / Config / Cross-cutting

### 5.1 Enums
_None for MVP._ The `custom_field*`, `metadata`, `migration`, and `configuration` enums are **out of MVP scope** (see §10).

### 5.2 DDL
_No MVP-owned tables in this domain._ The `user_settings`, `custom_fields`, `custom_field_mappings`, `metadatas`, `configurations`, and `migrations` tables are **out of MVP scope** (see §10).
> **users / roles / companies** = NO table (IAM/Platform projection — see §6).

### 5.3 API contract
```proto
// user.proto (projected from IAM)
service UserService {
  rpc ListUsers(ListUserRequest) returns (ListUsersResponse);      // USER_ACCESS
  rpc AllUsers(Empty) returns (UsersResponse);                     // USER_ACCESS
  rpc InviteUser(UserInput) returns (UserResponse);                // USER_CREATE
  rpc GetUser(GetByIdRequest) returns (UserResponse);              // USER_ACCESS
  rpc UpdateUser(UpdateUserInput) returns (UserResponse);          // USER_UPDATE
  rpc DeleteUser(GetByIdRequest) returns (BoolResponse);           // USER_DELETE
  rpc CurrentUser(Empty) returns (CurrentUserResponse);            // [] (+permissions)
  rpc MobileUpdateDevice(UserDeviceInput) returns (UserDeviceResponse); // USER_UPDATE
}
// role.proto (projected from IAM)
service RoleService {
  rpc CreateRole(RoleInput) returns (RoleResponse);            // SETTINGS_CREATE
  rpc ListRoles(ListRoleRequest) returns (ListRolesResponse); // SETTINGS_ACCESS
  rpc GetRole(GetByIdRequest) returns (RoleResponse);         // SETTINGS_ACCESS
  rpc GetRoleUsers(GetByIdRequest) returns (UsersResponse);   // SETTINGS_ACCESS
  rpc UpdateRole(UpdateRoleInput) returns (RoleResponse);     // SETTINGS_UPDATE
  rpc DeleteRole(GetByIdRequest) returns (BoolResponse);      // SETTINGS_DELETE
}
// company.proto (super-admin; projected from IAM)
service CompanyService {
  rpc ListCompanies(ListCompanyRequest) returns (ListCompaniesResponse);   // super-admin
  rpc GetCompanyWarehouses(GetByIdRequest) returns (WarehousesResponse);   // super-admin
}
// NOTE: CustomFieldService, CustomFieldMappingService, MetadataService, ConfigurationService
// and UserSettingService are out of MVP scope (see §10).
// dashboard.proto
service DashboardService {
  rpc Overview(Empty) returns (DashboardOverviewResponse);
  rpc Statics(DashboardStaticsOrderRequest) returns (DashboardStaticsOrderResponse);
  rpc StaticsStatuses(DashboardStaticsStatusesRequest) returns (DashboardStaticsStatusesResponse);
  rpc TopFiveDamaged(Empty) returns (DashboardDamagedProductResponse);
  rpc TopFiveExpired(Empty) returns (DashboardExpiredProductResponse);
}
// report.proto (read-only over inventory tables)
service ReportService {
  rpc OnHand(ListReportRequest) returns (ReportOnHandResponse);            // REPORTONHAND_ACCESS
  rpc OnHandExport(ListReportRequest) returns (ReportOnHandResponse);      // REPORTONHAND_EXPORT
  rpc Summary(ListReportRequest) returns (ReportSummaryResponse);          // []
  rpc SummaryExport(ListReportRequest) returns (ReportSummaryResponse);    // []
  rpc Transaction(ListReportRequest) returns (ReportTransactionResponse);  // REPORTTRANSACTION_ACCESS
  rpc ExpiryDate(ListReportRequest) returns (ReportExpiryDateResponse);    // REPORTEXPIRED_ACCESS
  rpc ExpiryDateExport(ListReportRequest) returns (ReportExpiryDateResponse);
  rpc ItemHistory(ListReportRequest) returns (ReportItemHistoryResponse);  // REPORT_ITEM_HISTORY_ACCESS
  rpc ItemHistoryExport(ListReportRequest) returns (ReportItemHistoryResponse); // ..._EXPORT
  rpc StockInOut(ListReportRequest) returns (ReportStockInOutResponse);    // REPORTSTOCKINOUT_ACCESS
  rpc StockInOutExport(ListReportRequest) returns (ReportStockInOutResponse); // ..._EXPORT
}
// upload.proto (S3 presign)
service UploadService {
  rpc MobileUploadAvatar(CreateUploadLinkInput) returns (CreateUploadLinkResponse); // []
  rpc MobileUpload(CreateUploadLinkInput) returns (CreateUploadLinkResponse);       // []
}
```

---

## 6. Cross-service projections & integration

### 6.1 IAM/OMS/Platform-owned entities (no WMS tables)
`UserService`, `RoleService`, `CompanyService`, `WarehouseService` are **thin transport + usecase that call `iam-service`** (Connect client) per request and map results into WMS response shapes. **Decision (resolved):** **synchronous Connect calls** for MVP; add a cached Kafka-synced read-model later only if latency requires.

### 6.2 Kafka consumers + outbox (mirror iam-service)
- `transport/consumer.go` per integration module; subscribe to topics, decode → call usecase command. Use the **transactional outbox** for all WMS-emitted events (write inside the same `transaction.WithTx`).
- Map source broker contracts → Kafka topics (preserve names/payloads where external services depend on them):
  - `consumer.oms`: InboundOrder/OutboundOrder/Product create/cancel/update.
  - `consumer.iam`: `PROJECT_CREATED` → org bootstrap (5 system zones); `PROJECT_CONNECTED` (OMS↔WMS) → create partner.
  - `consumer.platform`: warehouse-contract created/deleted → partner sync.
  - `consumer.wms`: order/inventory/zone state cascades (picking→picked, packing→packed, putaway→inbound status, special-zone location creation).
  - `consumer.message`: synchronous RPC-style data exposure to other services.
- `cron.job`: daily `inventory_period` create (Redis lock, fan-out per org); 30-min draft-checking cleanup.

### 6.3 Auth & permissions
- **Token validation (delegated to IAM — wms-service has NO JWT secret).** Unlike iam-service (which parses the `Authorization: Bearer` JWT locally with `JWT_SECRET` in `cmd/api/auth.go: parseBearer`), wms-service does **not** hold the signing secret. Its auth interceptor validates each request's bearer token by calling **`iam.v1.AuthService/Authenticate`** (`AuthenticateRequest{access_token}` → `AuthenticateResponse{user_id, jti, role, org_id, org_code, org_roles}`) — IAM is the single source of truth for token validation.
- **Calling `Authenticate` requires the IAM service secret.** That procedure is gated in iam-service `cmd/api/auth.go` `proceduleRules` on `{SecretService, SecretWeb}` — it is **not** reachable with a normal user JWT. So wms-service must present IAM's service secret in the **`secret-key`** header on the Authenticate call (resolves to `SecretService` via IAM's `resolveSecretRole`). Wire an `IAM_SERVICE_SECRET` (+ `IAM_SERVICE_URL`) env var and a Connect `AuthServiceClient` in `main.go`; the interceptor injects `secret-key` on every Authenticate call.
- **Populate ctx + caching.** Map the `AuthenticateResponse` into ctx claims via `cserver.SetAuthClaims` (user id, jti, role) + `cserver.SetOrgContext` (org id/code + `org_roles[]`). `org_id` for every query and for write-time stamping comes from these claims (`cserver`), **never from a request header**. This adds a synchronous IAM round-trip per request; for MVP that is **acceptable and shipped as-is** (sync-only). A `jti`/token-hash claims cache (short TTL ≤ access-token TTL) is **deferred** — add it only if latency measurements show IAM round-trips are a bottleneck (matches §6.1 sync-first, cache-later stance).
- **Permissions:** port `EWMSPermissionCode` (~94 codes) into `internal/constants/permission.go`; map every rpc procedure → required code in `cmd/api/auth.go` `proceduleRules`. `[]` = authenticated-only; public checking rpcs excluded from the auth interceptor. RBAC is checked against the `role`/`org_roles` returned by `Authenticate`.

---

## 7. Frontend (`apps/wms-web`, mirror iam-web)

- **Stack:** Next.js 15 + React 19 + AntD 5 + `@connectrpc/connect-query` + next-intl + SCSS modules + `@vtuanjsorg/ui` + `@vtuanjsorg/api-client`. **No axios, no `wms-models`.**
- **Transport/auth:** reuse iam-web `src/lib/{transport,interceptors,auth,refresh-token,connect-error}.ts`. JWT via `Authorization: Bearer` only (Go service convention; legacy WMS sent raw JWT — conscious change). **No `X-TENANT-ID`/org header** — the org (selected project) is baked into the JWT claims at login, so the server derives it from the token, not from request metadata.
- **Org selection:** port WMS `/token` project/company selection into iam-web's login/token flow so iam mints a JWT scoped to the chosen org; store the selection client-side and expose via `CommonProvider`.
- **Feature folders:** one `use*` hook in `_logic/`, presentational in `_ui/`, thin page shell. Lists → `PageCard`+`FilterForm`+`BaseTable`; details → `Tabs`+`*Tab`. Each old `*.service.ts` axios call → `WmsXxxQuery.<method>` connect-query hook.
- **Route coverage:** every route in [`04-pages.md`](./docs-wms-migration/04-pages.md) → `(private)/...`; public driver-register → `(public)/...`.
- **Specialized UI preserved as transport-agnostic components:** Mapbox location maps, barcode/QR/RFID label printing (`react-to-print`/`react-barcode`), Excel (`xlsx`).

---

## 8. Build order, codegen & verification

### 8.1 Phases (each a full vertical slice: domain→repo→usecase→transport→proto→wiring→tests, with web pages following each backend phase)
0. **Foundations:** scaffold `apps/wms-service` (cmd/api, config, IAM-delegated auth interceptor [Connect `AuthServiceClient` + `secret-key`/`IAM_SERVICE_SECRET`, calls `AuthService/Authenticate` — see §6.3], health rpc) + `proto/wms/v1/common.proto` + `apps/wms-web` shell (login/token/org-select, AppLayout). Then `counter`.
1. **Master data & warehouse:** product, product_group, partner, label, warehouse_zone, warehouse_location (+warehouse_location_items), point, storage, warehouse.
2. **Inventory & stock:** inventory (+trans/period), adjust_request, transfer_request (+items), unit_load.
3. **Inbound:** inbound_order, receipt_note, receipt_issue, put_away, checking.
4. **Outbound:** outbound_order, batch_order, picklist (+oo/items), packing, delivery_note (+oo/items).
5. **Admin/reporting:** report, dashboard, aggregation, upload, + IAM projections (user/role/company/warehouse).
6. **Integration:** consumer.oms/wms/iam/platform/message, cron.job.

### 8.2 Codegen per module
1. Add sqlc block to `sqlc.yaml` (copy an iam-service block, swap paths).
2. Write `repository/queries/<table>.sql` (`SaveX` upsert, `UpdateX` CAS, `GetXByID`, `ListX` + `CountX` with `-- :if` filters, child-item bulk upsert).
3. `just sqlc wms-service` → `repository/db/` + querier mock. `just mock wms-service` for domain/usecase mocks. `just proto` after proto edits. `just generate` (gazelle) after Go import changes.

### 8.3 Verification
- Unit tests (mock repo) for usecase logic; `usecase/integration_test.go` (real DB, tx-isolated, `TRUNCATE` in SetupTest). Transport tests for proto↔domain mapping.
- `just check` (gazelle+build+test) before pushing; `bazel test //apps/wms-service/...`.
- Web: `vitest` component tests + Playwright e2e against `localhost:3000`.

---

## 9. Resolved decisions

1. **IAM/OMS/Platform access** (User/Role/Company/Warehouse): **synchronous Connect calls** for MVP; cached Kafka-synced read-model deferred. Auth token validation likewise sync-only — `jti` claims cache **deferred** (see §6.3).
2. **PostGIS** for `point` geospatial: **deferred** — MVP stores plain `latitude`/`longitude` columns; no PostGIS extension dependency. Revisit only if server-side spatial queries are required.
3. **Mobile RPC surface**: **deferred** — build web parity first, add `Mobile*` rpcs per module afterward (no live mobile client requires the old API during cutover). `Mobile*` rpcs in §1–5 are reference-only for now.
8. **Deployment model**: **greenfield** — no legacy Mongo→Postgres data is migrated. Enum string values still mirror the WMS TS enums for external API/event compatibility, but id/`code` preservation and an ETL/cutover plan are **not** required.
4. **Nested items — relational only where independently accessed.** Child tables: `picklist_outbound_orders`/`picklist_items`/`picklist_item_locations` (web `UpdateLocations` mutates per-item locations), `put_away_items`/`put_away_item_locations` (web remove-location/remove-planning), `warehouse_location_items` (inventory job), `inbound_order_items`/`outbound_order_items`/`batch_order_items`/`receipt_note_items`/`adjust_request_items`/`transfer_request_items` (item-level search / per-line inventory transactions). **JSONB instead** (only ever loaded/saved whole, not searched): `products.additional_uoms`+`combo_items`, `warehouse_zones`/`warehouse_locations.capacity_by_uoms`, `inventory_period.locations`, `unit_loads.items`, `packings.items`(+locations), `delivery_notes.outbound_orders`+`items`(+locations).
5. **`transfer_request.items`**: **promoted to child table** (`transfer_request_items`), with a `data jsonb` overflow column for the source's schema-less `Mixed` fields.
6. **Reporting**: **computed live** over `inventory_trans`/`inventory_period`; read-optimized rollup deferred.
7. **Counter strategy**: **per-(org,name) counter table** with row-lock `UPDATE...RETURNING` (preserves per-day `current_date` reset semantics).

## 10. MVP scope exclusions

Deferred out of the MVP (not built initially — removed from the schema and API above):
- **Mobile RPC surface:** all `Mobile*` rpcs across §1–5 — build web parity first, add per module afterward. (Resolves §9.3.)
- **PostGIS:** `points` uses plain `latitude`/`longitude`; no `geography`/GiST. (Resolves §9.2.)
- **Auth claims cache:** sync IAM `Authenticate` per request; no `jti` cache. (See §6.3.)
- **Data migration / ETL & cutover:** greenfield deploy — no legacy data carried over. (Resolves §9.8.)
- **Tables/modules:** `configurations`, `migrations`, `metadatas`, `custom_fields`, `custom_field_mappings`, `user_settings` (and their enums + `*Service` rpcs).
- **Sub-arrays kept as JSONB (not promoted to child tables):** `products.additional_uoms` + `products.combo_items`; `warehouse_zones.capacity_by_uoms`; `warehouse_locations.capacity_by_uoms`; `inventory_period.locations`; `unit_loads.items`; `packings.items` (incl. per-item `locations`); `delivery_notes.outbound_orders` + `delivery_notes.items` (incl. per-item `locations`). These are config/snapshots or arrays only ever read/written whole — see §0.2 and §9.4. (Promotable to child tables later via expand migration if an independent-query need appears.)
- **Sub-arrays promoted to child tables (kept relational):** `warehouse_locations.items` (→ `warehouse_location_items`); `put_away_items.locations/planning_locations` (→ `put_away_item_locations` with `is_planning`); item `locations[]` in picklist items (→ `picklist_item_locations`); plus the line-item tables for inbound/outbound/batch/receipt/adjust/transfer/picklist (item-level search or per-line inventory transactions).
- **Columns dropped:** base columns `created_by` / `updated_by` jsonb snapshots and `active`; `adjust_requests.general` (→ flat `remark`); `outbound_orders.note` / `batch_orders.note` (→ `text`); all `attachment`/`attachments`/`certs`/`driver_attachment`/`security_attachment` jsonb columns (→ shared `attachments` table via `ref_id+ref_type`); `custom_field_mapping` on `receipt_notes` / `picklists` / `delivery_notes`.
- Org bootstrap (`PROJECT_CREATED`) seeds only the 5 system zones — no default metadata/custom-fields/configuration.
