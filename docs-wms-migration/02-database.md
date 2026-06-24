# WMS Database Reference (MongoDB → PostgreSQL)

> Source: Mongoose schemas in `apps/wms-service/src/libs/modules/*/schema.ts` and domain types in `packages/wms-models/lib/*`. See `00-overview.md` for the multi-tenancy model and migration notes. Every collection is tenant-scoped unless stated; `BaseDocument` adds `_id`, `createdAt`, `updatedAt` (and on many: `deletedAt`, `active`, `createdBy`).

---

# Master Data & Warehouse

# Master-Data & Warehouse Domain — Database Schemas

Source service: `apps/wms-service` (NestJS + Mongoose, `tenancy-mongoose`). Target: Go + Postgres.

## Conventions

**`BaseDocument`** (`apps/wms-service/src/libs/database/base.schema.ts`) — every collection below extends it (unless noted), contributing these fields:

| Field | Type | Req | Notes / Ref |
|-------|------|-----|-------------|
| _id | string | yes | App-generated UUID (`wareflex-utils/lib/uuid`), NOT Mongo ObjectId. PK. |
| createdAt | Date | — | Set by `{timestamps:true}` |
| updatedAt | Date | — | Set by `{timestamps:true}` |
| createdBy | RefUser (Mixed) | — | Embedded `{_id,no,name,...}` user ref |
| updatedBy | RefUser (Mixed) | — | Embedded user ref |
| active | boolean | — | Default `true` |
| deletedAt | Date | — | Soft-delete marker (presence ⇒ deleted) |

**Tenant scoping** — every business collection carries `tenantId: string`. The runtime uses `tenancy-mongoose` so queries are tenant-filtered; `tenantId` here equals the WMS warehouse/project id (see Warehouse note). In Postgres model this as a mandatory `tenant_id` column on every table + composite indexes/PK including it.

**Shared embedded sub-schemas** (`apps/wms-service/src/libs/schema/*`), referenced by many collections:

- **Dimension** (`dimension.ts`, `_id:false`): `length?:number`, `width?:number`, `height?:number`.
- **Attachment** (`attachment.ts`): `_id:string`, `no:string`, `name:string`, `imageUrl:string`, `type:AttachmentType`, `extension:string`, `isCover?:boolean`, `uid?:string`.
- **Metadata** (`metadata.ts`): `_id:string`, `tenantId:string`, `vi:string`, `en:string`, `type:string`, `system:boolean`, `abr?:string`, `priority?:number`, `group?:string`, `no:number`, `isUsed?:boolean`. (A localized lookup/dictionary entry — UoM, product type, label, etc. Stored embedded as a denormalized snapshot.)
- **RefEntity** (`refEntity.ts`): `_id:string`, `no:string`, `name?:string`, `phone?:string`. Generic embedded reference.
- **RefPartner** (`refPartner.ts`): `_id:string`, `no:string`, `name?:string`, `companyName:string`, `representative?:string`, `phone?:string`, `email?:string`, `address?:string`.
- **RefOMS** (`refOMS.ts`, `_id:false`): `entityId:string`, `entityNo:string`, `tenant:string`, `createdAt:Date`, `createdBy:RefUser`. Link back to source OMS record.
- **CapacityByUOM** (`capacityByUOM.ts`, `_id:false`): `uom:Metadata`, `quantity:number`.
- **ProductMeasure** (`productMeasure.ts`, `_id:false`): `baseBarcode?:string`, `firstConversionUnit?:ConversionUnit`, `secondConversionUnit?:ConversionUnit`. Each **ConversionUnit** (`_id:false`): `unitA:Metadata`, `unitB:Metadata`, `conversionRate:number`, `dimension:Dimension`, `grossWeight:number`, `barcode:string`.

---

### Product (`Products`)
Module: `apps/wms-service/src/libs/modules/product`. Model: `packages/wms-models/product`. Purpose: WMS-side product/item master. Synced from OMS (no create/update API; only read + sync commands). `type=COMBO` products carry `comboItems`.

| Field | Type | Req | Notes / Ref |
|-------|------|-----|-------------|
| tenantId | string | yes | Tenant scope |
| no | string | yes | Business code. **Unique index** `{no:1}` |
| type | EType | yes | SINGLE / COMBO |
| general | ProductGeneral (embedded) | yes | See sub-schema below |
| storageType | EStorageType | — | NORMAL / AIR_CONDITION |
| additionalUOMs | AdditionalUOM[] (embedded) | — | Alternate units; see sub-schema |
| customer | RefPartner (embedded) | — | Owning customer/partner |
| measure | ProductMeasure (embedded) | — | Base barcode + 2 conversion units |
| refOMS | RefOMS (embedded) | — | Source OMS link |
| isUsed | boolean | — | In-use flag (often computed) |
| comboItems | ProductCombo[] (embedded) | — | Only for COMBO type |
| productionInfo | ProductInfo | — | **@deprecated**, not actively written |
| environment | `{temperature:MinMax, warehouseType:Metadata}` | — | **@deprecated** |

**Sub-schema `ProductGeneral` (`_id:false`):**

| Field | Type | Req | Notes |
|-------|------|-----|-------|
| name | string | yes | |
| sku | string | yes | |
| barcode | string | yes | |
| attachments | Attachment[] | — | |
| group | `{_id:string,name:string,no:string}` | — | Product-group snapshot (embedded `GroupDocument`) |
| unitGrossWeight | number | — | |
| productType | Metadata | — | |
| productUoM | Metadata | yes | Base unit of measure |
| productDimension | Dimension | — | |
| outboundMethod | EOutboundMethod | — | FIFO / FEFO / LIFO |
| shelfLife | number | — | days |
| enableRFID | boolean | — | |
| epcPrefix | string | — | |
| management | `{lotManagement:boolean, serialManagement:boolean, expiryManagement:boolean}` (Mixed) | — | Tracking flags |
| alertExpiryDate | number | — | **@deprecated** |
| unitNetWeight | number | — | **@deprecated** |
| unitValue | number | — | **@deprecated** |
| expiryManagement | boolean | — | **@deprecated** |
| attachment | Attachment | — | **@deprecated** (singular) |

**Sub-schema `AdditionalUOM` (`_id:false`):** `_id:number`, `barcode:string`, `uom:Metadata`, `conversionRate:number`, `conversionUOM:Metadata`, `conversionRefId:number` (null ⇒ refs base uom).

**Sub-schema `ProductCombo`** (extends RefEntity, has own `_id`): `_id`, `no`, `name:string`, `sku:string`, `uom:Metadata`, `quantity:number`.

**Enums:** `EType{SINGLE,COMBO}`, `EStorageType{NORMAL,AIR_CONDITION}`, `EOutboundMethod{FIFO,FEFO,LIFO}` (`shared/enum`).
**Indexes:** unique `{no:1}`; `autoIndex:true`, `timestamps:true`.
**Relationships:** `customer` → Partner; `general.group` → ProductGroup (snapshot); `comboItems[]` → other Products; `refOMS` → external OMS product.

---

### ProductGroup (`ProductGroups`)
Module: `apps/wms-service/src/libs/modules/product.group`. Model: `packages/wms-models/product.group` (extends OMS `ProductGroup` + `customer`). Purpose: grouping/category of products per customer.

| Field | Type | Req | Notes / Ref |
|-------|------|-----|-------------|
| tenantId | string | yes | Tenant scope |
| no | string | yes | Business code. **Unique index** `{no:1}` |
| status | EProductGroupStatus | yes | From `wms-models/product.group` enum |
| name | string | yes | |
| customer | RefPartner (embedded) | — | Owning customer |

**Enums:** `EProductGroupStatus` (defined in `wms-models/product.group`).
**Indexes:** unique `{no:1}`; `timestamps`, `autoIndex`.
**Relationships:** `customer` → Partner. Referenced by Product.general.group.

---

### WarehouseZone (`WarehouseZones`)
Module: `apps/wms-service/src/libs/modules/warehouse.zone`. Model: `packages/wms-models/warehouse.zone`. Purpose: a zone within a warehouse; parent of locations. A zone defines a grid (row × column × level) of locations. `type=RACK` uses levels; `type=FLOOR` does not.

| Field | Type | Req | Notes / Ref |
|-------|------|-----|-------------|
| tenantId | string | yes | Tenant scope |
| no | string | yes | Business code. **Unique index** `{no:1}` |
| prefix | string | yes | Code prefix (uppercased, ≤10 non-space chars), used to generate location codes |
| type | EWarehouseZoneType | yes | FLOOR / RACK |
| row | number | yes | Default 1 |
| column | number | yes | Default 1 |
| level | number | —/yes | Required when RACK |
| binCount | number | — | ≤5 |
| dimension | Dimension (embedded) | — | |
| labels | Metadata[] (embedded) | — | |
| capacityByTon | number | — | |
| capacityByUOMs | CapacityByUOM[] (embedded) | — | |
| remark | string | — | |
| system | boolean | yes | Default false; system-created (special) zones |
| function | EZoneFunction | yes | INBOUND/OUTBOUND/STORAGE/DAMAGED/PACKING |
| name | string | yes | ≤50 chars |
| isUsedCapacityByTon | boolean | — | |
| isUsedCapacityByUOMs | boolean | — | |
| separatorLocationSymbol | string | — | Default `.`; joins prefix/row/col when building location no |
| isUsedZonePrefix | boolean | — | Default true; if false must set defaultRowName |
| defaultRowName | string | — | |

**Enums:** `EWarehouseZoneType{FLOOR,RACK}`, `EZoneFunction{INBOUND,OUTBOUND,STORAGE,DAMAGED,PACKING}`.
**Indexes:** unique `{no:1}`; `timestamps`, `autoIndex`.
**Relationships:** belongs to a Warehouse (tenant = warehouse). **Parent of** WarehouseLocation via `WarehouseLocation.zone._id == WarehouseZone._id` (also matched by `zone.no`). Creating rows/columns/levels generates child WarehouseLocations.

---

### WarehouseLocation (`WarehouseLocations`)
Module: `apps/wms-service/src/libs/modules/warehouse.location`. Model: `packages/wms-models/warehouse.location`. Purpose: a physical bin/slot inside a zone; holds inventory items. Leaf of the warehouse→zone→location hierarchy.

| Field | Type | Req | Notes / Ref |
|-------|------|-----|-------------|
| tenantId | string | yes | Tenant scope |
| no | string | yes | Business code (built from zone prefix + coords). **Unique index** `{no:1}` |
| zone | RefEntity (embedded) | yes | **Parent ref** `{_id,no,name?,phone?}` → WarehouseZone |
| dimension | Dimension (embedded) | — | |
| labels | Metadata[] (embedded) | — | |
| capacityByTon | number | — | |
| capacityByUOMs | CapacityByUOM[] (embedded) | — | |
| remark | string | — | |
| itemCount | number | — | Cached count of items |
| status | EWarehouseLocationStatus | yes | AVAILABLE/UNAVAILABLE/OCCUPIED |
| system | boolean | yes | Default false; system/special location |
| location | LocationDocument (embedded, `_id:false`) | — | Grid coords; see below |
| function | EZoneFunction | yes | Inherited from zone function |
| isUsedCapacityByTon | boolean | — | |
| isUsedCapacityByUOMs | boolean | — | |
| customer | RefEntity (embedded) | — | Reserved-for customer |
| isLoaded | boolean | — | Default false; whether it currently holds stock |
| items | WarehouseLocationItem[] (embedded) | — | Current contents; updated by inventory-trans background job keyed by locationId |

**Sub-schema `location` (`LocationDocument`, `_id:false`):** `row:number`, `column:number`, `level:number`, `bin:number`, `rowName?:string` (default ''), `columnName?:string`, `levelName?:string`, `binName?:string`.

**Sub-schema `WarehouseLocationItem` (`_id:false`):** `_id:string` (uuid default), `inventoryId:string`, `itemNo:string`, `quantity:number`. (Response-only enrich fields `packageHU/itemName/sku/additionalUOMs` are NOT persisted.)

**Enums:** `EWarehouseLocationStatus{AVAILABLE,UNAVAILABLE,OCCUPIED}`, `EZoneFunction` (see zone).
**Indexes:** unique `{no:1}`; `timestamps`, `autoIndex`.
**Relationships:** `zone` → WarehouseZone (parent). `items[].inventoryId` → inventory transactions/inventory. `customer` → Partner. Deleting a zone cascades to delete its locations (pipeline `delete.with.zone`).

---

### Partner (`Partners`)
Module: `apps/wms-service/src/libs/modules/partner`. Model: `packages/wms-models/partner`. Purpose: business partners (currently customers); referenced by products, groups, locations.

| Field | Type | Req | Notes / Ref |
|-------|------|-----|-------------|
| tenantId | string | yes | Tenant scope |
| no | string | yes | Business code. **Unique index** `{no:1}` |
| general | PartnerGeneral (embedded, `_id:false`) | yes | See below |
| registered | Registered (embedded, `_id:false`) | — | registration + representative |
| contact | PartnerContact (embedded, `_id:false`) | — | name/phone/email |
| bank | BankInfo (embedded, `_id:false`) | — | bankName/accountName/accountNumber |
| certs | Attachment[] (embedded) | — | Certificate attachments |
| status | EPartnerStatus | yes | ACTIVATED / DEACTIVATE |
| source | EPartnerSource | — | Default NON_WAREFLEX; WAREFLEX/NON_WAREFLEX |

**Sub-schema `PartnerGeneral` (`_id:false`):** `types:EPartnerType[]`, `tax:string`, `companyName:string`, `companyPhone:string`, `companyEmail:string`, `officeAddress:string`.
**Sub-schema `Registered` (`_id:false`):** `registration:{name:string,address:string}`, `representative:{name:string,phone:string,email:string}`.
**Sub-schema `PartnerContact` (`_id:false`):** `name:string`, `phone:string`, `email:string`.
**Sub-schema `BankInfo` (`_id:false`):** `bankName:string`, `accountName:string`, `accountNumber:string`.

**Enums:** `EPartnerType{CUSTOMER}`, `EPartnerStatus{ACTIVATED,DEACTIVATE}`, `EPartnerSource{WAREFLEX,NON_WAREFLEX}`.
**Indexes:** unique `{no:1}`; `timestamps`, `autoIndex`.
**Relationships:** referenced (as RefPartner snapshot) by Product.customer, ProductGroup.customer, WarehouseLocation.customer. WAREFLEX-source partners are synced/connected from external (pipeline `create.from.external` / `disconnect.partner`).

---

### Label (`Labels`)
Module: `apps/wms-service/src/libs/modules/label`. Model: `packages/wms-models/label`. Purpose: colored labels/tags attached to operational entities (zones/locations, notes).

| Field | Type | Req | Notes / Ref |
|-------|------|-----|-------------|
| tenantId | string | — | Tenant scope (declared `@Prop()` untyped) |
| name | string | yes | Label text |
| color | string | yes | Hex/color string |
| entity | EEntity | yes | Which entity the label applies to |

**Enums:** `EEntity{ReceiptNote,PutAwayNote,Picklist,DeliveryNote}`.
**Indexes:** none declared beyond `_id`; `timestamps`, `autoIndex`.
**Relationships:** referenced by zone/location `labels[]` (as Metadata snapshots) and by note entities per `entity`.

---

### Counter (`Counters`)
Module: `apps/wms-service/src/libs/modules/counter`. Model: `packages/wms-models/counter`. Purpose: sequence/number generator for producing business `no` codes (per name/prefix/date). Write-only repository, no HTTP controller.

| Field | Type | Req | Notes / Ref |
|-------|------|-----|-------------|
| name | string | yes | Counter key/name |
| prefix | string | — | Code prefix |
| format | string | — | Number format pattern |
| startingCounter | number | yes | Initial value |
| currentCounter | number | yes | Current/last issued value |
| currentDate | string | — | e.g. `25JUL23` — used to reset per-day sequences |

**Note:** extends BaseDocument but has **no `tenantId` field** in the schema (counters are managed at the tenant DB connection level via tenancy-mongoose). `timestamps`, `autoIndex`.
**Indexes:** none beyond `_id`.
**Relationships:** none; consumed internally by other modules' write paths to mint `no` values.

---

### Warehouse — NOT a WMS collection
Module: `apps/wms-service/src/libs/modules/warehouse` contains only `warehouse.controller.ts`, `warehouse.service.ts`, `warehouse.module.ts` — **no schema, no Mongo collection in wms-service.** A "warehouse" is an IAM **Project** (app=WMS). `WarehouseService`/`WarehouseController` fetch projects over the message broker (`IAM_BROKER.PROJECT_ALL_FOR_USER` / `PROJECT_ALL_FOR_ORG`) and map them into a `Warehouse`/`WarehouseForUser` shape:

- `Warehouse` (`wms-models/shared/entity`): `_id?`, `no?`, `name?`, `address?:Address` (+ runtime `warehouseNumber`, `type`, `company`, `tenantId`).
- `WarehouseForUser` (`wms-models/warehouse`): `_id`, `name`, `address`, `company:RefEntity`, `type`, `warehouseNumber`, `tenantId`.

**Hierarchy:** Warehouse (= IAM project = `tenantId`) → WarehouseZone (`tenantId` scope) → WarehouseLocation (`zone._id`). In Postgres, the warehouse/project id is the `tenant_id` discriminator on zones/locations/products/etc.; the warehouse entity itself lives in the IAM/identity service, not here.


---

# Inventory & Stock Control

# Inventory & Stock-Control Domain — Database Schema

WMS service (`apps/wms-service`), NestJS + Mongoose, multi-tenant (`tenancy-mongoose`). Target: Go + Postgres.

**`BaseDocument`** (`apps/wms-service/src/libs/database/base.schema.ts`) is inherited by every collection below and adds these columns. Not repeated in each table:

| Field | Type | Req | Notes |
|-------|------|-----|-------|
| `_id` | String | Yes | Primary key. Default = `uuid()` (string UUID, NOT Mongo ObjectId). Some modules generate custom ids (see Inventory). |
| `createdAt` | Date | No | Auto via `timestamps:true`. |
| `createdBy` | RefUser (Mixed) | No | Embedded `{ _id, name, system? }`. JSONB in Postgres. |
| `updatedAt` | Date | No | Auto via `timestamps:true`. |
| `updatedBy` | RefUser (Mixed) | No | Embedded `{ _id, name, system? }`. |
| `active` | Boolean | No | Default `true`. Soft-delete flag. |
| `deletedAt` | Date | No | Soft-delete timestamp. |

**Tenant scoping:** every collection carries an explicit `tenantId: string`. The `tenancy-mongoose` plugin auto-injects `tenantId` into reads/writes when a query is run with `tenancy: true` (most mediator messages set this). In Postgres this becomes a `tenant_id` column that every query must filter.

**Shared embedded sub-schema — `MetadataSchema`** (`@libs/schema`, used as `itemPackageHU`, `packageHU`): represents a unit-of-measure / packaging handling-unit. Fields: `_id` (String), `tenantId` (String), `vi` (String), `en` (String), `type` (String), `system` (Boolean), `abr?` (String), `priority?` (Number), `group?` (String), `no` (Number), `isUsed?` (Boolean, response-only). Stored as an embedded object — flatten to JSONB or a `metadata` FK in Postgres.

**Shared embedded sub-schema — `AttachmentSchema`** (`@libs/schema`): `_id`, `name`, `imageUrl`, `type` (EAttachment enum: File|Image|Video|Form|Signature), `extension`, `isCover?`, `no?`, `uid?`.

---

### Inventory (`Inventories`)
Module: `apps/wms-service/src/libs/modules/inventory`. Schema `schema.ts`, interface `packages/wms-models/inventory/base.ts` (`Inventory extends BaseEntity`). Purpose: the **current stock master** — one row per distinct (item + package + lot/batch + received/expiry) stock unit. `quantity` is the running on-hand balance; it is mutated by inventory.trans commands. This is the "NEW Inventory table" (newer model alongside the older trans-summation approach).

| Field | Type | Req | Notes / Ref |
|-------|------|-----|-------------|
| `itemReceivedDate` | Date | No | Date stock received into warehouse. |
| `batchNo` | String | No | Batch identifier. |
| `tenantId` | String | No | Tenant scope. |
| `customerId` | String | No | Owning customer (RefPartner) id. |
| `customerNo` | String | No | Customer code. |
| `itemNo` | String | No | Product SKU/item number → `Products.no`. |
| `itemPackageHU` | Metadata (embedded) | No | Packaging/UoM (MetadataSchema). |
| `itemName` | String | No | Denormalized product name. |
| `itemProductionDate` | Date | No | Manufacture date. |
| `itemExpiryDate` | Date | No | Expiry (drives FEFO/FIFO recommend logic). |
| `quantity` | Number | No | **On-hand balance.** Increased/created by ledger commands; `$inc` updated. Must stay ≥ 0 (enforced in increase handler). |
| `refId` | String | No | Source doc id (e.g. receipt note) that created the stock. |
| `refNo` | String | No | Source doc number. |
| `lotNo` | String | No | Lot identifier. |
| `volume` | Number | No | On-hand volume (signed-accumulated like quantity). |
| `weight` | Number | No | On-hand weight. |

**Enums:** none on this schema.
**Indexes:** none declared explicitly (`autoIndex:true`, `_id` only). Recommend `(tenantId, itemNo, itemPackageHU._id)`.
**Relationships:** `itemNo`→Product; `customerId`→Partner; created from ReceiptNote completion (refId/refNo). Has many `InventoryTrans` rows via `InventoryTrans.inventoryId`. `_id` may be a custom id generated by `generateInventoryId()` = `YYMMDD-HHmmss-<base64url(4 rand bytes)>` (UTC), unless caller supplies `inventoryId`.

---

### InventoryTrans (`InventoryTrans`)
Module: `apps/wms-service/src/libs/modules/inventory.trans`. Schema `schema.ts`, interface `packages/wms-models/inventory.trans/base.ts`. Purpose: the **immutable stock ledger / audit trail**. Every mutation of `Inventory.quantity` writes one row here. On-hand can also be reconstructed by summing `quantity` grouped by item/package/location. No controller — driven by mediator commands/queries only.

| Field | Type | Req | Notes / Ref |
|-------|------|-----|-------------|
| `inventoryId` | String | No | → `Inventories._id` (parent stock row). |
| `weight` | Number | No | Signed weight delta (sign matches quantity). |
| `volume` | Number | No | Signed volume delta. |
| `itemReceivedDate` | Date | No | Copied from inventory. |
| `batchNo` | String | No | |
| `tenantId` | String | No | Tenant scope. |
| `customerId` | String | No | |
| `customerNo` | String | No | |
| `itemNo` | String | No | → Product. Indexed. |
| `itemPackageHU` | Metadata (embedded) | No | MetadataSchema. |
| `itemProductionDate` | Date | No | |
| `itemExpiryDate` | Date | No | |
| `locationId` | String | No | → `WarehouseLocations._id` where movement occurred. |
| `locationNo` | String | No | Location code. |
| `quantity` | Number | No | **Signed delta.** `+N` for *_IN, `−N` for *_OUT (see ledger rules). Sample: `5`, `-6`. |
| `type` | EInventoryTransType | No | Movement type (enum below). Drives sign. |
| `refId` | String | No | Source doc id (receipt/order/transfer/adjust/picklist). |
| `refNo` | String | No | Source doc number. |
| `transactionId` | String | No | **Unique idempotency key.** Composite string built by callers, e.g. `refId::itemId::packageHUId::locationId::inventoryId`. Duplicate insert (Mongo 11000) is swallowed (logged, not thrown). |
| `rfids` | String[] | No | Optional RFID tags. |
| `pickPackageHUId` | String | No | Package HU used during pick. |
| `pickQuantity` | Number | No | Picked qty (unsigned business value). |
| `lotNo` | String | No | |

**Enums — `EInventoryTransType`** (`packages/wms-models/inventory.trans/enum.ts`): `TRANSFER_IN`, `TRANSFER_OUT`, `PICK`, `PUT`, `INBOUND_IN`, `INBOUND_OUT`, `PACKING_IN`, `PACKING_OUT`, `OUTBOUND_IN`, `OUTBOUND_OUT`, `ADJUST_IN`, `ADJUST_OUT`.

**Ledger sign & mutation rules** (`apps/wms-service/src/libs/modules/inventory/util.ts`, `command/increase.ts`, `command/create.ts`):
- `enrichInventoryTrans()` makes quantity/volume/weight **negative** for `PICK, TRANSFER_OUT, ADJUST_OUT, INBOUND_OUT, OUTBOUND_OUT, PACKING_OUT`; **positive** (abs) for all others.
- `allowCreateInventory()`: only `INBOUND_IN` creates a new `Inventories` row (via `CreateInventoryCommand`).
- `allowIncreaseInventory()`: only `OUTBOUND_OUT, ADJUST_IN, ADJUST_OUT` actually `$inc` the parent `Inventories.quantity`; other types in the increase path only read the inventory and write the ledger row (the `$inc` is handled elsewhere or the row is left for trans-summation). Result is rejected if resulting `quantity < 0`.
- Each command also fires `CreateInventoryTransactionCommand` (writes this collection) and `UpdateLocationItemCommand` (updates `WarehouseLocations` item map). All inside one Mongoose session/transaction.

**Indexes:** `{ itemNo: 1 }`; `{ transactionId: 1 }` **unique** (idempotency).
**Relationships:** `inventoryId`→Inventory; `itemNo`→Product; `locationId`→WarehouseLocation; `refId`→ReceiptNote / OutboundOrder / TransferRequest / AdjustRequest / PickList depending on `type`.

---

### InventoryPeriod (`InventoryPeriod`)
Module: `apps/wms-service/src/libs/modules/inventory.period`. Schema `schema.ts`, interface `packages/wms-models/inventory.period/base.ts`. Purpose: **per-item per-period (daily) closing-stock snapshot** so reports don't re-sum the entire ledger. One row per item+package+period, written once/day via upsert. No controller — created by a scheduled command, read via queries.

| Field | Type | Req | Notes / Ref |
|-------|------|-----|-------------|
| `startPeriod` | Date | No | Period window start. |
| `endPeriod` | Date | No | Period window end. |
| `tenantId` | String | No | Tenant scope. |
| `customerId` | String | No | |
| `customerNo` | String | No | |
| `itemNo` | String | No | → Product. |
| `itemPackageHU` | Metadata (embedded) | No | MetadataSchema. |
| `locations` | InventoryPeriodLocation[] (Mixed) | No | Per-location stock breakdown at snapshot. Sub-fields below. |
| `period` | String | No | Period key, `YYYYMMDD` (e.g. `20240109`). |
| `importInPeriod` | Number | No | Sum of inbound movements in window. |
| `exportInPeriod` | Number | No | Sum of outbound movements in window. |
| `startStock` | Number | No | Opening balance. Computed `= endStock − importInPeriod + exportInPeriod`. |
| `endStock` | Number | No | Closing balance (from CalcInvAtPoint). |

**Embedded `InventoryPeriodLocation`** (Mixed array, `packages/wms-models/inventory.period/base.ts`): `locationId` (String), `locationNo` (String), `quantity` (Number), `expiryDate` (Date), `inventoryId` (String), `receivedDate` (Date), `batchNo` (String), `lotNo` (String).

**Enums:** none.
**Indexes:** none declared (`autoIndex:true`). Service queries group by `{itemNo, itemPackageHU._id}` filtered by `customerNo/itemNo/period` — recommend `(tenantId, itemNo, period)` unique.
**Relationships:** `itemNo`→Product; reads from Inventory (`CalcInvAtPointQuery`) + InventoryTrans (transactions-in-period) to compute values; denormalized snapshot (no live FKs).

---

### AdjustRequest (`AdjustRequests`)
Module: `apps/wms-service/src/libs/modules/adjust.request`. Schema `schema.ts`, interface `packages/wms-models/adjust.request/base.ts`. Purpose: a stock-adjustment document (gain/loss correction). On creation each line emits an inventory transaction (`ADJUST_IN`/`ADJUST_OUT`).

| Field | Type | Req | Notes / Ref |
|-------|------|-----|-------------|
| `no` | String | No | Adjust-request number (CounterService-generated). |
| `tenantId` | String | No | Tenant scope (set from metrics). |
| `items` | Item[] (embedded `ItemSchema`) | No | Adjustment lines (sub-fields below). |
| `general` | General (embedded, `_id:false`) | No | `remark?` (String), `attachments?` (AttachmentDocument[]). |

**Embedded `Item` (`ItemSchema`):**

| Field | Type | Req | Notes |
|-------|------|-----|-------|
| `_id` | String | Yes | Line id. |
| `no` | String | Yes | Product no. |
| `name?` | String | No | |
| `sku?` | String | No | |
| `packageHU` | Metadata (embedded) | Yes | MetadataSchema. |
| `location` | RefLocation (embedded `{_id,no}`) | Yes | Target warehouse location. |
| `systemQuantity?` | Number | No | System qty before adjust. |
| `cbm?` | Number | No | Volume-per-unit for delta calc. |
| `adjustType` | EInventoryTransType | Yes | `ADJUST_IN` or `ADJUST_OUT`. |
| `adjustQuantity` | Number | Yes | Signed adjust delta. |
| `finalQuantity?` | Number | No | Expected resulting qty. |
| `reason` | EAdjustReasonType | Yes | Enum below. |
| `remark?` | String | No | Max 200 chars. |
| `attachments?` | Attachment (embedded) | No | Single attachment. |
| `adjustExpiryDate` | Date | Yes | |
| `inventoryId` | String | Yes | → `Inventories._id` being adjusted. |
| `grossWeight` / `dimension` | — | No | Interface-only, NOT stored (enriched from Product on read). |

**Enums — `EAdjustReasonType`** (`packages/wms-models/adjust.request/enum.ts`): `GOODS_NOT_FOUND`, `SERIOUS_DAMAGE`, `DATA_ENTRY_ERROR`, `LIQUIDATION`, `OTHER`. Plus `adjustType` uses `EInventoryTransType` (ADJUST_IN/ADJUST_OUT).
**Indexes:** none declared (`autoIndex:true`). Recommend `(tenantId, no)`, `(tenantId, createdAt)`, `(tenantId, items.adjustType)`.
**Relationships:** `items[].inventoryId`→Inventory; `items[].no`→Product; `items[].location._id`→WarehouseLocation. On create (in a transaction) each item sends `IncreaseInventoryCommand` → writes one InventoryTrans (`refId`=AdjustRequest._id, `refNo`=no, `transactionId` = `_id::itemId::packageHUId::locationId::inventoryId`) and mutates Inventory.

---

### TransferRequest (`TransferRequests`)
Module: `apps/wms-service/src/libs/modules/transfer.request`. Schema `schema.ts`, interface `packages/wms-models/transfer.request/base.ts`. Purpose: intra-warehouse stock move between locations. Each line generates a `TRANSFER_OUT` from source and `TRANSFER_IN` to each destination.

| Field | Type | Req | Notes / Ref |
|-------|------|-----|-------------|
| `no` | String | No | Transfer number (CounterService). Unique index. |
| `tenantId` | String | No | Tenant scope. |
| `remark` | String | No | |
| `attachments` | AttachmentDocument[] (embedded) | No | AttachmentSchema array. |
| `items` | TransferRequestItem[] (**Mixed**) | No | Transfer lines (sub-fields below). Stored as `SchemaTypes.Mixed` (schema-less). |

**`TransferRequestItem`** (Mixed, interface `packages/wms-models/transfer.request/base.ts`): `_id`, `no`, `name`, `sku`, `inventoryId`, `packageHU` (Metadata), `location` (TransferRequestLocation = `{_id,no,quantity}` source), `newLocations` (TransferRequestLocation[] destinations), `itemExpiryDate`. (Detail responses add `general` from Product.)

**Enums:** none stored. Create flow uses `EInventoryTransType.TRANSFER_OUT/TRANSFER_IN`.
**Indexes:** `{ no: 1 }` **unique**. Recommend also `(tenantId, createdAt)`.
**Relationships:** `items[].inventoryId`→Inventory; `items[].no`→Product; `location._id`/`newLocations[]._id`→WarehouseLocation. On create (transaction): per item, `TRANSFER_OUT` of total move-qty from source, then `TRANSFER_IN` per destination location (validates source ≠ destination). Volume/weight computed from Product dimensions × packageHU.

---

### UnitLoad (`UnitLoads`)
Module: `apps/wms-service/src/libs/modules/unit.load`. Schema `schema.ts`, interface `packages/wms-models/unit.load/base.ts`. Purpose: a pallet / handling unit (LPN) grouping inventory items, optionally tied to an outbound order.

| Field | Type | Req | Notes / Ref |
|-------|------|-----|-------------|
| `tenantId` | String | No | Tenant scope. |
| `no` | String | No | Unit-load number. Unique index. |
| `name` | String | No | **@deprecated** legacy field. |
| `prefix` | String | No | Numbering prefix. |
| `system` | Boolean | No | System/auto-generated flag. |
| `status?` | EUnitLoadStatus | No | `LOADED` / `EMPTY`. |
| `items?` | UnitLoadItem[] (embedded `_id:false`) | No | Contained stock (sub-fields below). |
| `outboundOrder?` | RefEntity (embedded) | No | → Outbound order ref. |

**Embedded `UnitLoadItem`** (`_id:false`, stored subset): `_id` (=locationId+inventoryId), `locationId`, `locationNo`, `inventoryId`, `quantity`, `itemNo`. (Interface declares many more optional product-detail fields — `no, name, sku, uom, packageHU, itemCount, unitValue, totalValue, grossWeight, volume, productionDate, shelfLife, expiryDate, productDimension, attachment, productType, measure, barcode, batchNo` — but only the six above are persisted by the schema.)

**Enums — `EUnitLoadStatus`** (`packages/wms-models/unit.load/enum.ts`): `LOADED`, `EMPTY`.
**Indexes:** `{ no: 1 }` **unique**.
**Relationships:** `items[].inventoryId`→Inventory; `items[].locationId`→WarehouseLocation; `items[].itemNo`→Product; `outboundOrder`→OutboundOrder.

---

### Point (`Points`)
Module: `apps/wms-service/src/libs/modules/point`. Schema `point.schema.ts`, interface `packages/wms-models/point/base.ts`. Purpose: a geographic logistics endpoint (delivery/pickup location, e.g. POD/POL) with geocoded address + GeoJSON coordinates, used in shipment/TMS routing.

| Field | Type | Req | Notes / Ref |
|-------|------|-----|-------------|
| `customer` | LocationCustomer (embedded `{_id,name,no}`) | No | Owning customer. |
| `address` | AddressDocument (embedded `AddressSchema`) | No | Full geocoded address (sub-fields below). |
| `location` | Location (embedded `{type,coordinates}`) | No | GeoJSON Point. `type='Point'`, `coordinates:[lon,lat]`. |
| `tenantId` | String | No | Tenant scope (set from metrics). |
| `contact` | LocationContact (embedded `{name?,mobile?}`) | No | Contact person. |
| `iataCode` | String | No | Airport/port code. |

**Embedded `AddressDocument`** (`AddressSchema`, `BaseAddress`): `_id`, `name?`, `path`, `street`, `province`, `provinceId?`, `district`, `districtId?`, `ward`, `wardId?`, `landmark?`, `country`, `latitude`, `longitude`, `link?`.

**Enums — `PointType`** (`packages/wms-models/point/base.ts`, used in list filter not stored): `POD` (Point of Delivery), `POL` (Point of Loading).
**Indexes:** `{ location: '2dsphere' }` (non-unique, sparse) for geospatial `$near`/`$geoWithin` queries → PostGIS `geography` + GiST in Postgres.
**Relationships:** `customer._id`→Partner/customer. Standalone master referenced by shipment/TMS flows.

---

### Storage — no collection
Module: `apps/wms-service/src/libs/modules/storage`. Has **no Mongoose schema** — it is a stateless service that issues pre-signed S3 upload links (`StorageCreator` from `base-backend`). No table to migrate. (API documented in inventory.api.md for completeness.)


---

# Inbound

# Inbound Domain — Database Schema (Mongoose → Postgres migration reference)

WMS service: `apps/wms-service`. Models: `packages/wms-models/<module>`.
Multi-tenancy: a tenancy-mongoose layer scopes every collection by tenant via the DB/connection (each tenant resolves to its own database/connection). `BaseDocument` injects `_id`, `createdAt`, `updatedAt` (Mongoose `timestamps: true`) and the soft-delete/audit fields `createdBy`, `updatedBy`, `active`, `deletedAt`. Most docs also carry an explicit `tenantId` string for cross-tenant safety. In Postgres, `tenantId` should become a NOT NULL column on every table (or a per-tenant schema), and embedded arrays/sub-objects below become child tables or JSONB.

Collection-name resolution: `@Schema({ collection: ModelTokens.X })` where `ModelTokens` is defined in `packages/wms-models/common/token.ts` (re-exported via `apps/wms-service/src/libs/common/constants/token.ts`). Relevant tokens:
`InboundOrder='InboundOrders'`, `ReceiptNote='ReceiptNotes'`, `ReceiptIssue='ReceiptIssues'`, `PutAwayNote='PutAwaysNotes'`, `Checking='Checkings'`.

---

### InboundOrder (`InboundOrders`)
Module: `apps/wms-service/src/libs/modules/inbound.order`. Purpose: header for goods expected to arrive at a warehouse; the root of the inbound flow (receipt notes and put-away derive from it). May originate in WMS or be pushed from OMS.

| Field | Type | Req | Notes / Ref |
|-------|------|-----|-------------|
| `_id` | ObjectId | Y | BaseDocument |
| `tenantId` | string | Y | tenant scope |
| `no` | string | Y | order number; **unique index** |
| `warehouseNo` | string | Y | warehouse code |
| `warehouse` | RefPartner | Y | → Partners |
| `transporter` | RefPartner | Y | → Partners |
| `transportation` | OrderTransportation | Y | nested (see below) |
| `general` | InboundOrderGeneral | Y | nested (see below) |
| `items` | InboundOrderItem[] | Y | min 1; nested array (see below) |
| `totalCount` | TotalCount[] | N | per-package-HU totals |
| `totalGrossWeight` | number | Y | grams |
| `totalVolume` | number | Y | |
| `totalValue` | number | Y | |
| `remark` | string | N | |
| `wmsStatus` | E_WMSStatusInbound | Y | enum |
| `qcStatus` | EQualityControl | N | enum, set on completion |
| `source` | EOrderSource | Y | WMS or OMS |
| `refOMS` | RefOMS | N | back-ref to OMS order |
| `allowCreateReceiptNote` | boolean | N | default true; backend-controlled |
| `createdAt`/`updatedAt` | Date | Y | BaseDocument |
| `createdBy`/`updatedBy` | RefUser | N | `{_id, name, system?}` |
| `active` | boolean | N | soft delete |
| `deletedAt` | Date | N | |

**Sub-schema `InboundOrderGeneral` (`_id:false`):** `customer` RefPartner (→Partners, req), `address` BaseAddress (req), `source` OrderSource (req), `contactName` string (req), `contactPhone` string (req), `expectedArrivalDate` Date (req), `attachments` Attachment[] (opt), `referNo` string (opt), `shipperName`/`shipperPhone`/`shipperLicense` string (opt), `transporterNo` string (opt, DEPRECATED — use root `transporter`).

**Sub-schema `OrderSource`:** `_id` string, `type` EOrderSourceType (WAREHOUSE|SUPPLIER), `no` string, `name` string (opt), `companyName` string (opt).

**Sub-schema `InboundOrderItem` (array):** `_id` string, `batchNo` string, `no` string (line seq), `name` string, `sku` string, `barcode` string, `uom` Metadata, `packageHU` Metadata, `itemCount` number, `unitValue` number, `totalValue` number, `grossWeight` number (g), `volume` number, `productionDate` Date (opt), `shelfLife` number days (opt), `expiryDate` Date (opt), `productDimension` Dimension (opt), `attachment` Attachment (opt), `productType` Metadata (opt), `measure` ProductMeasure (opt). All non-opt fields required.

**Sub-schema `RefPartner`:** `_id`, `no`, `companyName` (req); `name`, `representative`, `phone`, `email`, `address` (opt). → Partners.

**Sub-schema `BaseAddress`:** `_id`, `path`, `street`, `province`, `district`, `ward`, `country`, `latitude`, `longitude` (req); `name`, `provinceId`, `districtId`, `wardId`, `landmark`, `link` (opt).

**Sub-schema `Metadata`** (uom/packageHU/productType): `_id`, `tenantId`, `vi`, `en`, `type`, `system`, `no` (req); `abr`, `priority`, `group`, `isUsed` (opt). → Metadatas.

**Sub-schema `Dimension` (`_id:false`):** `length`, `width`, `height` numbers (opt).

**Sub-schema `Attachment`:** `_id`, `name`, `imageUrl`, `type` (EAttachment), `extension` (req); `isCover`, `no`, `uid` (opt).

**Sub-schema `TotalCount` (`_id:false`):** `packageHU` Metadata, `quantity` number.

**Sub-schema `OrderTransportation` (`_id:false`):** `type` EOrderTransportationType (WAREFLEX|THIRD_PARTY_LOGISTIC|SELF_DELIVERY); plus one of: `wareflex` {shipmentNo, companyName?, companyNo?, truckTypes?[], trailerTypes?[], truckingOperations?(FTL|LTL)}, `thirdParty` {orderId, type(GHN|LALAMOVE|GHTK|NINJA_VAN|AHAMOVE)}, `selfDelivery` {name, phone, licensePlate}.

**Sub-schema `RefOMS` (`_id:false`):** `entityId`, `entityNo`, `tenant`, `createdAt`, `createdBy` RefUser (all opt). Back-reference to the OMS order (likely a different database/system).

**Sub-schema `ProductMeasure` (`_id:false`):** `baseBarcode` (opt), `firstConversionUnit`/`secondConversionUnit` ConversionUnit (opt). ConversionUnit = {unitA Metadata, unitB Metadata, conversionRate number, dimension Dimension, grossWeight number, barcode string}.

**Enums:**
- `E_WMSStatusInbound`: DRAFT, NEW, RECEIVING, RECEIVED, IN_PROGRESS, COMPLETED, CANCELLED, ACCEPTED
- `EQualityControl`: FULL_RECEIVED, FULL_RECEIVED_DAMAGED, INSUFFICIENT, INSUFFICIENT_DAMAGED, RETURN_ALL, RETURN_DAMAGED
- `EOrderSource`: WMS, OMS
- `EOrderSourceType`: WAREHOUSE, SUPPLIER
- `EOrderTransportationType`: WAREFLEX, THIRD_PARTY_LOGISTIC, SELF_DELIVERY
- `EThirdPartyLogistic`: GHN, LALAMOVE, GHTK, NINJA_VAN, AHAMOVE
- `EAttachment`: File, Image, Video, Form, Signature
- `ESystem` (createdBy/updatedBy.system): OMS, WMS, TMS, PLATFORM, IAM, DRIVER

**Indexes:** `{ no: 1 }` unique.

**Relationships:** `warehouse`, `transporter`, `general.customer` → Partners; `general.source` → Warehouse/Supplier entity; `items[].uom/packageHU/productType`, `totalCount[].packageHU` → Metadatas; `refOMS` → external OMS order. Children that point back here: ReceiptNotes (`inboundOrder._id`, `inboundOrders[]._id`), PutAwaysNotes (`items[].inboundId/inboundNo`), ReceiptIssues (`order._id`).

---

### ReceiptNote (`ReceiptNotes`)
Module: `apps/wms-service/src/libs/modules/receipt.note`. Purpose: records actual goods receipt against an inbound order (ordered vs actual quantities, batch/serial, inbound staging location). Gateway to put-away.

| Field | Type | Req | Notes / Ref |
|-------|------|-----|-------------|
| `_id` | ObjectId | Y | BaseDocument |
| `tenantId` | string | Y | tenant scope |
| `no` | string | Y | receipt number; **unique index** |
| `lotNo` | string | N | lot number |
| `inboundOrder` | RefEntity {_id,no} | Y | → InboundOrders |
| `inboundOrders` | ReceiptNoteInboundOrder[] | N | DEPRECATED multi-order array |
| `items` | ReceiptNoteItem[] | Y | nested array (see below) |
| `inboundLocation` | RefLocation (Mixed) | Y | → WarehouseLocations (staging) |
| `status` | EReceiptNoteStatus | Y | enum |
| `general` | ReceiptNoteGeneral | Y | nested (see below) |
| `putAwayAutoCreate` | boolean | N | default false |
| `isAllowCreatePutAway` | boolean | N | default false |
| `rejectReason` | string | N | |
| `customFieldMapping` | RefCustomFieldMapping (Mixed) | N | → CustomFieldMappings |
| `completedAt` | Date | N | |
| `locked` | boolean | N | default false; true once put-away created |
| `createdAt`/`updatedAt` | Date | Y | BaseDocument |
| `createdBy`/`updatedBy`/`active`/`deletedAt` | — | — | BaseDocument audit/soft-delete |

**Sub-schema `ReceiptNoteGeneral` (`_id:false`):** `actualArrivalTime` Date (opt, deprecated), `remark` string (opt), `assignee` RefEntity {_id,no} (opt, → Users), `attachments` Attachment[] (opt), `storageDate` Date (opt).

**Sub-schema `ReceiptNoteItem` (array):** `_id`, `no` (req); `name`, `sku` (opt); `uom` Metadata (opt), `quantity` number (req, ordered), `actualQuantity` number (req, received), `grossWeight`/`netWeight` number (opt), `expiryDate`/`productionDate` Date (opt), `serial`/`batchNo` string (opt), `volume` number (opt), `packageHU` Metadata (opt), `measure` ProductMeasure (opt), `productDimension` Dimension (req), `attachment` Attachment (opt), `rfids` string[] (opt), `inventoryId` string (opt, → Inventories), `barcode` string (opt).

**Sub-schema `ReceiptNoteInboundOrder` (array, DEPRECATED):** `_id`, `no` (req), `remark` (opt), `customer` RefPartner {_id,code,name,type} (opt), `shipperName`/`shipperPhone` (opt), `items` ReceiptNoteItem[] (req), `referNo` (opt).

**Enums:**
- `EReceiptNoteStatus`: NEW, IN_PROGRESS, COMPLETED, CANCELLED

**Indexes:** `{ no: 1 }` unique; `{ 'inboundOrders._id': 1 }` non-unique.

**Relationships:** `inboundOrder._id` (+ `inboundOrders[]._id`) → InboundOrders; `inboundLocation` → WarehouseLocations; `general.assignee` → Users; `items[].uom/packageHU` → Metadatas; `items[].inventoryId` → Inventories; `customFieldMapping` → CustomFieldMappings. Children: PutAwaysNotes (`receipts[]._id/no`, `items[].receiptId/receiptNo`), ReceiptIssues (`receipt._id`, `item._id`).

---

### ReceiptIssue (`ReceiptIssues`)
Module: `apps/wms-service/src/libs/modules/receipt.issue`. Purpose: per-line discrepancy/issue raised during receiving (damaged, shortage, etc.) against a receipt-note item and the underlying inbound order.

| Field | Type | Req | Notes / Ref |
|-------|------|-----|-------------|
| `_id` | string (UUID) | Y | BaseDocument |
| `receipt` | RefEntity {_id,no,name?,phone?} | N | → ReceiptNotes |
| `item` | RefEntity {_id,no,name?,phone?} | Y | → ReceiptNote item (`items[]._id`) |
| `order` | RefEntity {_id,no,name?,phone?} | Y | → InboundOrders |
| `sku` | string | Y | |
| `quantity` | number | Y | DTO: min 1 |
| `note` | string | N | DTO: max 200 chars |
| `attachments` | Attachment[] | N | DTO: max 5 |
| `createdAt`/`updatedAt` | Date | Y | BaseDocument |
| `createdBy`/`updatedBy` | RefUser {_id,name,system?} | N | BaseDocument |
| `active` | boolean | N | default true |
| `deletedAt` | Date | N | |

**Sub-schema `Attachment`:** `_id`, `name`, `imageUrl`, `type` (EAttachment), `extension`; `isCover?`, `no`, `uid?`.

**Enums:**
- `EAttachment` (attachment type): File, Image, Video, Form, Signature
- `ESystem` (createdBy/updatedBy.system): OMS, WMS, TMS, PLATFORM, IAM, DRIVER

**Indexes:** none beyond defaults; Mongoose `timestamps: true`.

**Relationships:** `receipt._id` → ReceiptNotes; `item._id` → a ReceiptNote `items[]._id`; `order._id` → InboundOrders.

---

### PutAwayNote (`PutAwaysNotes`)
Module: `apps/wms-service/src/libs/modules/put.away`. Purpose: instruction/record for moving received goods from the inbound/staging location to their planned and actual storage locations. Derived from one or more receipt notes.

| Field | Type | Req | Notes / Ref |
|-------|------|-----|-------------|
| `_id` | ObjectId | Y | BaseDocument |
| `tenantId` | string | Y | tenant scope |
| `no` | string | Y | put-away number; **unique index** |
| `status` | EPutAwayStatus | Y | enum |
| `inboundLocation` | RefEntity | N | → WarehouseLocations (staging source) |
| `general` | PutAwayNoteGeneral | Y | nested (see below) |
| `items` | PutAwayItem[] | Y | nested array (see below) |
| `receipts` | PutAwayReceipt[] | Y | nested array (DEPRECATED grouping) |
| `startDate` | Date | Y | set when started |
| `completedAt` | Date | N | |
| `isDispatch` | boolean | N | default false; true when started from mobile |
| `createdAt`/`updatedAt` | Date | Y | BaseDocument |
| `createdBy`/`updatedBy`/`active`/`deletedAt` | — | — | BaseDocument |

**Sub-schema `PutAwayNoteGeneral` (`_id:false`):** `assignee` RefEntity (req, → Users), `attachments` Attachment[] (opt, DEPRECATED), `remark` string (opt, DEPRECATED).

**Sub-schema `PutAwayReceipt` (array, DEPRECATED):** `_id`, `no` (req), `orders` RefOrder[] (req, → InboundOrders), `items` PutAwayItem[] (req).

**Sub-schema `PutAwayItem` (array):** `_id`, `no`, `name`, `sku`, `quantity` (req); `locations` PutAwayItemLocation[] (req, actual), `planningLocations` PutAwayItemLocation[] (req, planned), `uom` Metadata (req), `expiryDate` Date (req), `productionDate` Date (opt), `serial` string (req), `volume` number (req), `grossWeight` number (req), `packageHU` Metadata (req), `measure` ProductMeasure (opt), `productDimension` Dimension (req), `attachment` Attachment (opt, DEPRECATED), `customer` RefPartner (req, → Partners), `rfids` string[] (opt), `inventoryId` string (opt, → Inventories), `receiptId`/`receiptNo` string (opt, → ReceiptNotes), `inboundId`/`inboundNo` string (opt, → InboundOrders).

**Sub-schema `PutAwayItemLocation` (`_id:false`):** `_id`, `no` (req), `name` (opt), `quantity` number (req). → WarehouseLocations.

**Enums:**
- `EPutAwayStatus`: NEW, IN_PROGRESS, COMPLETED
- `EPutAwayAction`: CONFIRM, SAVE
- `EPutAwayActivityAction`: CREATE_PUT_AWAY, DELETE_PUT_AWAY, CHANGE_STATUS

**Indexes:** `{ no: 1 }` unique; `{ 'receipts._id': 1 }` non-unique.

**Relationships:** `general.assignee` → Users; `inboundLocation`, `items[].locations`/`planningLocations` → WarehouseLocations; `receipts[].orders` → InboundOrders; `items[].uom/packageHU` → Metadatas; `items[].customer` → Partners; `items[].inventoryId` → Inventories; `items[].receiptId/receiptNo` → ReceiptNotes; `items[].inboundId/inboundNo` → InboundOrders.

---

### Checking (`Checkings`)
Module: `apps/wms-service/src/libs/modules/checking`. Purpose: gate/dock check-in/check-out registry for drivers arriving (inbound) or departing (outbound); tracks the driver/vehicle lifecycle from public registration through close.

| Field | Type | Req | Notes / Ref |
|-------|------|-----|-------------|
| `_id` | ObjectId | Y | BaseDocument |
| `tenantId` | string | Y | tenant scope |
| `no` | string | Y | checking number; **unique index** |
| `status` | ECheckingStatus | Y | enum |
| `purpose` | ECheckingPurpose | Y | INBOUND or OUTBOUND |
| `registeredAt` | Date | Y | |
| `driverName` | string | Y | |
| `driverPhone` | string | Y | |
| `licensePlate` | string | Y | |
| `issueCase` | ECheckingIssueCase | N | set on check-out |
| `dock` | string | N | dock assigned at check-in |
| `orderCode` | string | N | associated order ref (string) |
| `customer` | string | N | customer identifier |
| `checkedInAt` | Date | N | |
| `checkedOutAt` | Date | N | |
| `driverAttachment` | Attachment[] | N | provided at creation/registration |
| `securityAttachment` | Attachment[] | N | provided at close |
| `registeredBy` | RefUser | N | → Users |
| `createdAt`/`updatedAt` | Date | Y | BaseDocument |
| `createdBy`/`updatedBy`/`active`/`deletedAt` | — | — | BaseDocument |

**Sub-schemas:** `Attachment[]` (`driverAttachment`, `securityAttachment`) — standard attachment schema (`_id`, `name`, `imageUrl`, `type`, `extension`, ...). `RefUser` (`registeredBy`) — `{_id, name, system?}`.

**Enums:**
- `ECheckingStatus`: DRAFT, NEW, CHECKED_IN, CHECKED_OUT, CLOSED
- `ECheckingPurpose`: INBOUND, OUTBOUND
- `ECheckingIssueCase`: NOT_QUALIFIED, NOT_ENOUGH_DOCUMENTS, REFUND_ALL_GOODS

**Indexes:** `{ no: 1 }` unique; `autoIndex: true`; `timestamps: true`.

**Relationships:** `registeredBy` → Users; `orderCode` is a loose string reference to an order (not an enforced FK); `dock` references a dock/location by code. No hard embedded FKs to other inbound collections — Checking is a parallel gate-control entity. Note: created via a public (unauthenticated) endpoint with tenant resolved/validated through the IAM broker, so `tenantId` is the critical scoping field.


---

# Outbound

# Outbound Domain — Database Schema (Mongo → Postgres migration reference)

Source: `apps/wms-service/src/libs/modules/{outbound.order,batch.order,picklist,packing,delivery.note}/schema.ts`
Types: `packages/wms-models/<name>/*`. Collection names resolved from `ModelTokens` in `packages/wms-models/common/token.ts`.

## Conventions

**Tenancy:** Service is multi-tenant via `tenancy-mongoose`. Every top-level collection carries an explicit `tenantId: string` prop (in addition to tenant scoping applied by the connection layer). For Postgres, treat `tenant_id` as a NOT NULL column on every root table and as the leading column of every index / FK; all queries must be scoped by tenant.

**BaseDocument** (`libs/database/base.schema.ts`) — mixed into every root document below. Fields:

| Field | Type | Req | Notes |
|-------|------|-----|-------|
| _id | string (UUID) | yes | App-generated UUID (default `uuid()`); NOT a Mongo ObjectId. Use as PK. |
| createdAt | Date | yes | Set by `timestamps:true`. |
| updatedAt | Date | yes | Set by `timestamps:true`. |
| createdBy | RefUser (Mixed) | no | Embedded user snapshot (schemaless Mixed). |
| updatedBy | RefUser (Mixed) | no | Embedded user snapshot (schemaless Mixed). |
| active | boolean | no | Default `true`. Soft-active flag. |
| deletedAt | Date | no | Soft-delete timestamp (null = not deleted). |

**Shared embedded sub-schemas** (defined in `libs/schema/*`, reused across collections). Listed once here; referenced by name in tables below.

- **Address** (`address.ts`): `_id` string, `name?` string, `path` string, `street` string, `province` string, `district` string, `ward` string, `landmark?` string, `country` string, `latitude` string, `longitude` string, `link?` string.
- **Attachment** (`attachment.ts`): `name` string, `imageUrl` string, `type` AttachmentType (string), `extension` string, `isCover?` boolean, `_id` string, `no` string, `uid?` string.
- **Dimension** (`dimension.ts`, `_id:false`): `length?` number, `width?` number, `height?` number.
- **Metadata** (`metadata.ts`): `tenantId` string, `vi` string, `en` string, `type` string, `system` boolean, `abr?` string, `priority?` number, `group?` string, `no` number, `isUsed?` boolean, `_id` string. (Localized lookup/reference value, e.g. UoM, packageHU, productType.)
- **ProductMeasure** (`productMeasure.ts`, `_id:false`): `baseBarcode?` string; `firstConversionUnit?` ConversionUnit; `secondConversionUnit?` ConversionUnit. **ConversionUnit** (`_id:false`): `unitA` Metadata, `unitB` Metadata, `conversionRate` number, `dimension` Dimension, `grossWeight` number, `barcode` string.
- **RefEntity** (`refEntity.ts`): `_id` string, `no` string, `name?` string, `phone?` string.
- **RefLocation** (`refEntity.ts`): `_id` string, `no` string.
- **RefPartner** (`refPartner.ts`): `name?` string, `companyName` string, `representative?` string, `phone?` string, `email?` string, `address?` string, `_id` string, `no` string.
- **RefOMS** (`refOMS.ts`, `_id:false`): `entityId` string, `entityNo` string, `tenant` string, `createdAt` Date, `createdBy` RefUser.
- **RefWarehouse** (`refWarehouse.ts`): `status` string, `addressPath` string, `addressName` string, `contactName` string, `contactPhone` string, `companyNo` string, `companyName` string, `_id` string, `no` string, `name?` string, `phone?` string.
- **TotalCount** (`totalCount.ts`, `_id:false`): `packageHU` Metadata, `quantity` number. (Used as arrays for per-packageHU quantity totals.)
- **OrderTransportation** (`order.transportation.ts`, `_id:false`): `type` EOrderTransportationType; `thirdParty?` {orderId string, type? EThirdPartyLogistic}; `wareflex?` {shipmentNo string, companyName? string, companyNo? string, truckTypes? ETruckType[], trailerTypes? ETrailerType[], truckingOperations? ETruckingOperation}; `selfDelivery?` {name string, phone string, licensePlate string}.

**Shared enums** (`packages/wms-models/shared/enum.ts` unless noted):
- `EOutboundMethod` = FIFO | FEFO | LIFO
- `EOrderSource` = WMS | OMS
- `EOrderDestinationType` = WAREHOUSE | CUSTOMER
- `EOrderType` = B2B | B2C | B2B_BATCH
- `EOrderPriority` = URGENT | HIGH | NORMAL
- `EOrderTransportationType` = WAREFLEX | THIRD_PARTY_LOGISTIC | SELF_DELIVERY
- `EThirdPartyLogistic` = GHN | LALAMOVE | GHTK | NINJA_VAN | AHAMOVE
- `ETruckingOperation` = FTL | LTL
- `E_WMSStatusOutbound` (`packages/base-models/enum.ts`) = DRAFT(deprecated) | NEW | ACCEPTED | PICKING | PICKED | PACKING | PACKED | COMPLETED | CANCELLED | HANDOVER

> Note on `@Prop` typing: a property declared on the interface but WITHOUT an `@Prop` decorator is NOT persisted by Mongoose (computed/populated at read time). These are flagged "(not persisted)" below.

---

### OutboundOrder (`OutboundOrders`)
Module: `apps/wms-service/src/libs/modules/outbound.order`. Purpose: A warehouse outbound (delivery) order — the central document of the outbound flow; created in WMS or imported from OMS, advances through picking/packing/handover.

| Field | Type | Req | Notes / Ref |
|-------|------|-----|-------------|
| _id, createdAt, updatedAt, createdBy, updatedBy, active, deletedAt | (BaseDocument) | — | See conventions. |
| tenantId | string | yes | Tenant scope. |
| warehouseNo | string | yes | Warehouse business number. |
| no | string | yes | Order number. **Unique index** `{no:1}`. |
| general | OutboundOrderGeneral (embedded) | yes | See sub-schema below. |
| items | OutboundOrderItem[] (embedded) | yes | Line items. See sub-schema. |
| totalCount | TotalCount[] | — | Per-packageHU quantity totals. |
| totalGrossWeight | number | — | |
| totalValue | number | — | |
| totalVolume | number | — | |
| remark | string | — | |
| wmsStatus | E_WMSStatusOutbound | — | Order lifecycle status. |
| refOMS | RefOMS (embedded) | — | Origin reference when source=OMS. |
| source | EOrderSource | — | Default `WMS`. |
| allowCreatePickList | boolean | — | Default `false`. |
| outboundLocation | RefEntity (embedded) | — | |
| type | EOrderType | — | |
| priority | EOrderPriority | — | |
| priorityNumber | number | — | Numeric priority for sorting. |
| note | OutboundOrderNote (embedded, `_id:false`) | — | `{shipping? string, packing? string}`. |
| transportation | OrderTransportation (embedded) | — | Shared transportation sub-schema. |
| attachments | Attachment[] | — | |
| totalCOD | number | — | |
| from | OrderAddress (embedded, `_id:false`) | — | Origin. `{address Address, _id string, no string, name? string, phone? string}`. |
| to | OutboundOrderAddress (embedded, `_id:false`) | — | Destination. `{entity RefPartner, contactName string, contactPhone string, address Address}`. |
| eta | Date | — | |
| etd | Date | — | |
| customer | RefPartner (embedded) | — | |
| picklistId | string | — | FK → PickList._id (denormalized). |
| picklistNo | string | — | FK → PickList.no (denormalized). |
| batchOrder | RefEntity (embedded) | — | FK → BatchOrder (via `batchOrder._id`). |

**Embedded sub-schema `general` (OutboundOrderGeneral, `_id:false`):**

| Field | Type | Req | Notes |
|-------|------|-----|-------|
| actualDeliveryDate | Date | — | |
| customer | RefPartner | — | |
| address | Address | — | |
| contactName | string | — | |
| contactPhone | string | — | |
| expectedDeliveryDate | Date | — | |
| attachments | Attachment[] | — | |
| referNo | string | — | |
| shipperName | string | — | optional |
| shipperPhone | string | — | optional |
| shipperLicense | string | — | optional |
| destination | OrderDestination | — | `{type EOrderDestinationType, companyName? string, _id string, no string, name? string}` (own `_id`). |

**Embedded sub-schema `items[]` (OutboundOrderItem, own `_id`):**

| Field | Type | Req | Notes |
|-------|------|-----|-------|
| outboundMethod | EOutboundMethod | — | |
| _id | string | — | Line id. |
| no | string | — | Product no. |
| name | string | — | |
| sku | string | — | |
| barcode | string | — | |
| uom | Metadata | — | Unit of measure ref. |
| packageHU | Metadata | — | Packaging unit ref. |
| itemCount | number | — | Quantity. |
| unitValue | number | — | |
| totalValue | number | — | |
| grossWeight | number | — | |
| volume | number | — | |
| productionDate | Date | — | |
| shelfLife | number | — | |
| expiryDate | Date | — | |
| productDimension | Dimension | — | |
| attachment | Attachment | — | optional |
| productType | Metadata | — | optional |
| measure | ProductMeasure | — | optional |

**Enums:** `wmsStatus`→E_WMSStatusOutbound; `source`→EOrderSource; `type`→EOrderType; `priority`→EOrderPriority; item `outboundMethod`→EOutboundMethod; `general.destination.type`→EOrderDestinationType.
**Indexes:** `{no:1}` unique; `autoIndex:true`, `timestamps:true`. (Tenant scoping applied by connection.)
**Relationships:** `picklistId`/`picklistNo` → PickList; `batchOrder._id` → BatchOrder; `refOMS` → external OMS order; `customer`/`general.customer`/`to.entity` → Partner; `outboundLocation` → warehouse location.

---

### BatchOrder (`BatchOrders`)
Module: `apps/wms-service/src/libs/modules/batch.order`. Purpose: A B2B batch (bulk) order from which multiple individual OutboundOrders are split/created; tracks remaining quantities per line.

| Field | Type | Req | Notes / Ref |
|-------|------|-----|-------------|
| _id, createdAt, updatedAt, createdBy, updatedBy, active, deletedAt | (BaseDocument) | — | See conventions. |
| tenantId | string | yes | Tenant scope. |
| no | string | yes | Batch order number. |
| warehouseNo | string | yes | |
| status | EBatchOrderStatus | yes | NEW \| ACCEPTED \| IN_PROGRESS \| COMPLETED. |
| items | BatchOrderItem[] (embedded) | yes | See sub-schema. |
| totalGrossWeight | number | — | |
| totalVolume | number | — | |
| totalValue | number | — | |
| totalCount | TotalCount[] | — | |
| from | OrderAddress (embedded, own `_id`) | — | `{address Address, _id, no, name?, phone?}`. |
| to | BatchOrderAddress (embedded, `_id:false`) | — | `{entity RefPartner, contactName string, contactPhone string, address Address}`. |
| eta | Date | — | |
| etd | Date | — | |
| refOMS | RefOMS (embedded) | — | |
| type | EOrderType | — | |
| priority | EOrderPriority | — | |
| priorityNumber | number | — | optional |
| note | BatchOrderNote (embedded, `_id:false`) | — | `{shipping? string, packing? string}`. |
| attachments | Attachment[] | — | |
| customer | RefPartner (embedded) | — | |
| orderCount | number | — | Count of derived outbound orders. |
| isAllowedCreateOrder | boolean | — | |
| transportation | OrderTransportation (embedded) | — | |
| totalSKU | number | — | |

**Embedded sub-schema `items[]` (BatchOrderItem, own `_id`):** same fields as OutboundOrderItem (outboundMethod, _id, no, name, sku, barcode, uom Metadata, packageHU Metadata, itemCount, unitValue, totalValue, grossWeight, volume, productionDate, shelfLife, expiryDate, productDimension Dimension, attachment? Attachment, productType? Metadata, measure? ProductMeasure) **plus** `remainingItem` number (qty not yet allocated to outbound orders).

**Enums:** `status`→EBatchOrderStatus (`packages/wms-models/batch.order/enum.ts`); `type`→EOrderType; `priority`→EOrderPriority; item `outboundMethod`→EOutboundMethod.
**Indexes:** none declared beyond defaults (NO unique index on `no` here — unlike the other collections); `autoIndex:true`, `timestamps:true`.
**Relationships:** Parent of OutboundOrders (children reference via `batchOrder._id`); `customer`/`to.entity` → Partner; `refOMS` → external OMS.

---

### PickList (`PickLists`)
Module: `apps/wms-service/src/libs/modules/picklist`. Purpose: A picking task grouping one or more outbound orders (with their item locations) assigned to a picker; drives the warehouse picking workflow.

| Field | Type | Req | Notes / Ref |
|-------|------|-----|-------------|
| _id, createdAt, updatedAt, createdBy, updatedBy, active, deletedAt | (BaseDocument) | — | See conventions. |
| assignee | RefEntity (embedded) | — | Picker. |
| totalCount | TotalCount[] | — | |
| startDate | Date | — | |
| endDate | Date | — | |
| packingLocation | RefEntity (embedded) | — | optional |
| tenantId | string | yes | Tenant scope. |
| no | string | yes | Picklist number. **Unique index** `{no:1}`. |
| status | EPicklistStatus | yes | NEW \| IN_PROGRESS \| COMPLETED \| CANCELLED. |
| outboundOrders | PicklistOutboundOrder[] (embedded) | yes | See sub-schema. |
| isAllowCreateDeliveryNote | boolean | — | Default `true`. |
| customFieldMapping | RefCustomFieldMapping (Mixed) | — | Schemaless custom-field payload. |
| isDispatch | boolean | — | Default `false`. |
| outboundLocation | RefEntity | — | **(not persisted — no @Prop)** computed at read. |
| general | PicklistGeneral | — | **(not persisted — no @Prop)**. |
| mobile | Mobile (`{startDate Date, endDate Date}`) | — | **(not persisted — no @Prop)**. |

**Embedded sub-schema `outboundOrders[]` (PicklistOutboundOrder, own `_id`):**

| Field | Type | Req | Notes |
|-------|------|-----|-------|
| _id | string | — | FK → OutboundOrder._id. |
| no | string | — | Order no. |
| customer | RefPartner | — | |
| items | PicklistItem[] | — | See sub-schema. |
| isPicked | boolean | — | Default `false`. |
| unitLoadId | string | — | |
| unitLoadNo | string | — | |
| refNo | string | — | **(not persisted)** |
| remark | string | — | **(not persisted)** |

**Embedded sub-schema `outboundOrders[].items[]` (PicklistItem, own `_id`):**

| Field | Type | Req | Notes |
|-------|------|-----|-------|
| _id | string | — | |
| no | string | — | |
| name | string | — | |
| sku | string | — | |
| uom | Metadata | — | |
| locations | PicklistItemLocation[] | — | See below. |
| itemCount | number | — | Quantity to pick. |
| expiryDate | Date | — | |
| serial | string | — | |
| batchNo | string | — | |
| barcode | string | — | |
| packageHU | Metadata | — | optional |
| productionDate | Date | — | optional |
| shelfLife | number | — | optional |
| productDimension | Dimension | — | optional |
| measure | ProductMeasure | — | optional |
| rfids | string[] | — | optional |
| outboundMethod | EOutboundMethod | — | |
| recommendLocations | PicklistRecommendLocation[] | — | **(not persisted)** `{expiryDate Date, _id string, no string}`. |
| deliveryQuantity | number | — | **(not persisted)** |
| grossWeight | number | — | **(not persisted)** |
| volume | number | — | **(not persisted)** |
| deliveryDate | Date | — | **(not persisted)** |
| unitValue | number | — | **(not persisted)** |
| totalValue | number | — | **(not persisted)** |
| attachment | Attachment | — | **(not persisted)** |
| productType | Metadata | — | **(not persisted)** |

**Embedded sub-schema `...items[].locations[]` (PicklistItemLocation, own `_id`):** `_id` string, `quantity` number, `locationId` string, `locationNo` string, `inventoryId` string, `pickedQuantity` number.

**Enums:** `status`→EPicklistStatus (`packages/wms-models/picklist/enum.ts`; also `EPicklistAction`=CONFIRM|SAVE used in flows); item `outboundMethod`→EOutboundMethod.
**Indexes:** `{no:1}` unique; `autoIndex:true`, `timestamps:true`.
**Relationships:** `outboundOrders[]._id` → OutboundOrder; `assignee`/`packingLocation`/`outboundLocation` → warehouse entity/user; `locations[].inventoryId`/`locationId` → Inventory/WarehouseLocation.

---

### Packing (`Packings`)
Module: `apps/wms-service/src/libs/modules/packing`. Purpose: A packing task for a single outbound order — produces a shipping label/package, records actual packed quantities and packing media (video/camera).

| Field | Type | Req | Notes / Ref |
|-------|------|-----|-------------|
| _id, createdAt, updatedAt, createdBy, updatedBy, active, deletedAt | (BaseDocument) | — | See conventions. |
| type | EOrderType | — | |
| priority | EOrderPriority | — | |
| note | string | — | |
| camera | string | — | optional |
| from | OrderAddress (embedded, `_id:false`) | — | `{address Address, _id, no, name?, phone?}`. |
| to | PackingAddress (embedded, `_id:false`) | — | extends RefEntity + `addressPath` string (not persisted) + `address` Address. |
| cod | number | — | optional |
| no | string | yes | Packing number. **Unique index** `{no:1}`. |
| tenantId | string | yes | Tenant scope. |
| status | EPackingStatus | yes | NEW \| IN_PROGRESS \| COMPLETED. |
| video | Attachment | — | optional |
| outboundOrder | PackingOutboundOrder (embedded, `_id:false`) | — | extends RefEntity + `createdAt?` Date. FK → OutboundOrder. |
| assignee | RefEntity (embedded) | — | |
| label | PackageLabel (embedded, `_id:false`) | — | See sub-schema. |
| items | PackingItem[] (embedded) | — | See sub-schema. |
| shippingPartner | EThirdPartyLogistic \| 'WAREFLEX' | — | String. |
| eta | Date | — | optional |
| etd | Date | — | optional |
| outboundLocation | RefLocation (embedded) | — | `{_id, no}`. |

**Embedded sub-schema `items[]` (PackingItem, own `_id`):** `_id`, `no`, `name`, `sku`, `barcode` strings; `uom` Metadata; `packageHU` Metadata; `itemCount` number; `unitValue` number; `totalValue` number; `grossWeight` number; `volume` number; `productionDate` Date; `shelfLife` number; `expiryDate` Date; `productDimension` Dimension; `attachment?` Attachment; `productType?` Metadata; `measure?` ProductMeasure; `actualQuantity?` number; `locations` PackingItemLocation[].
**Embedded sub-schema `items[].locations[]` (PackingItemLocation, own `_id`):** `_id` string, `quantity` number, `locationId` string, `locationNo` string, `inventoryId` string.
**Embedded sub-schema `label` (PackageLabel, `_id:false`):** `trackingNumber` string, `shippingPartner` (EThirdPartyLogistic|'WAREFLEX'), `orderCode` string, `items` PackingItem[], `from` PackingAddress, `to` PackingAddress, `orderDate` Date, `cod` number, `totalWeight` number, `shippingNote` string.

**Enums:** `status`→EPackingStatus (`packages/wms-models/packing/enum.ts`); `type`→EOrderType; `priority`→EOrderPriority; `shippingPartner`→EThirdPartyLogistic (or literal WAREFLEX).
**Indexes:** `{no:1}` unique; `autoIndex:true`, `timestamps:true`.
**Relationships:** `outboundOrder` → OutboundOrder; `assignee` → user; `outboundLocation`/`items[].locations[]` → warehouse location/inventory.

---

### DeliveryNote (`DeliveryNotes`)
Module: `apps/wms-service/src/libs/modules/delivery.note`. Purpose: A shipment/delivery document grouping one or more outbound orders for dispatch to a carrier; records shipping carrier details and delivery confirmation.

| Field | Type | Req | Notes / Ref |
|-------|------|-----|-------------|
| _id, createdAt, updatedAt, createdBy, updatedBy, active, deletedAt | (BaseDocument) | — | See conventions. |
| shipperName | string | — | |
| shipperPhone | string | — | |
| attachments | Attachment[] | — | optional |
| tenantId | string | yes | Tenant scope. |
| no | string | yes | Delivery note number. **Unique index** `{no:1}`. |
| refNo | string | — | External/reference number. |
| deliveryTime | Date | — | |
| outboundOrders | DeliveryNoteOrder[] (embedded) | — | See sub-schema. |
| customFieldMapping | RefCustomFieldMapping (Mixed) | — | Schemaless. |
| status | EDeliveryNoteStatus | — | WAITING_FOR_DELIVER \| DELIVERED. |
| note | string | — | optional |
| customer | RefPartner (embedded) | — | |
| type | EOrderType | — | |
| shippingCarrier | DeliveryNoteShippingCarrier (embedded, `_id:false`) | — | See sub-schema. |
| deliveryDate | Date | — | |

**Embedded sub-schema `outboundOrders[]` (DeliveryNoteOrder, own `_id`):**

| Field | Type | Req | Notes |
|-------|------|-----|-------|
| _id | string | — | FK → OutboundOrder._id. |
| no | string | — | |
| items | DeliveryNoteItem[] | — | See below. |
| eta | Date | — | optional |
| customer | any (Mixed) | — | Schemaless. |
| trackingNumber | string | — | optional |
| cod | number | — | optional |
| shippingNotes | string | — | optional |
| priority | EOrderPriority | — | optional |
| outboundLocation | RefEntity | — | optional |

**Embedded sub-schema `outboundOrders[].items[]` (DeliveryNoteItem, own `_id`):** `locations` DeliveryNoteItemLocation[]; `batchNo` string; `_id`, `no`, `name` strings; `uom` Metadata; `grossWeight` number; `volume` number; `productDimension?` Dimension; `packageHU?` Metadata; `measure?` ProductMeasure; `sku` string; `itemCount` number; `unitValue` number; `totalValue` number; `barcode` string; `outboundMethod` EOutboundMethod.
**Embedded sub-schema `...items[].locations[]` (DeliveryNoteItemLocation, `_id:false`):** `_id` string (default `uuid()`), `locationId` string, `locationNo` string, `inventoryId` string, `quantity` number, `pickingLocationId` string, `pickingLocationNo` string.
**Embedded sub-schema `shippingCarrier` (DeliveryNoteShippingCarrier, `_id:false`):** `type` EOrderTransportationType; `thirdParty?` {orderId string, type? EThirdPartyLogistic}; `wareflex?` {shipmentNo string, companyName?, companyNo?, truckTypes? ETruckType[], trailerTypes? ETrailerType[], truckingOperations? ETruckingOperation}; `selfDelivery?` {name string, phone string, licensePlate string}.

**Enums:** `status`→EDeliveryNoteStatus (`packages/wms-models/delivery.note/enum.ts`); `type`→EOrderType; `shippingCarrier.type`→EOrderTransportationType; item `outboundMethod`→EOutboundMethod; carrier nested→EThirdPartyLogistic/ETruckType/ETrailerType/ETruckingOperation.
**Indexes:** `{no:1}` unique; `autoIndex:true`, `timestamps:true`.
**Relationships:** `outboundOrders[]._id` → OutboundOrder; `customer` → Partner; `outboundOrders[].items[].locations[]` → inventory/picking locations.


---

# Admin / Config / Integration

# Admin / Config / Cross-cutting Domain — Database

WMS service (NestJS + Mongoose, `tenancy-mongoose` multi-tenant). Every persisted document extends **`BaseDocument`** which adds `_id`, `createdAt`, `updatedAt` (plus audit/soft-delete fields exposed via `BaseEntity`: `createdBy`/`updatedBy` as `RefUser {_id,name,system?}`, `active` default `true`, `deletedAt`). Tenancy is enforced per-tenant (each tenant maps to a separate logical Mongo database via `tenancy-mongoose`); documents ALSO carry an explicit `tenantId` string for cross-tenant fan-out / messaging. Collection strings come from `ModelTokens` (`packages/wms-models/common/token.ts`, re-exported by `apps/wms-service/src/libs/common/constants/token.ts`).

> **Ownership note:** `User`, `Role`, and `Company` are **NOT** persisted in WMS Mongo. They are owned by the IAM / Platform services and projected on-demand over the message broker (`IAM_BROKER` `PROJECT_MEMBER_*`, `PROJECT_ROLE_*`, `ORGANIZATION_*`). They are documented in `admin.api.md` (API surface) only; no WMS collection exists for them. The collections WMS actually owns in this domain are: **UserSettings, CustomFields, CustomFieldMappings, Metadatas, Configurations, Migrations**.

---

### UserSetting (`UserSettings`)
Module: `apps/wms-service/src/libs/modules/user.setting/user.setting.schema.ts`. Purpose: per-user UI/preferences store — one document per user, holding an open-ended key→value bag.

| Field | Type | Req | Notes / Ref |
|-------|------|-----|-------------|
| _id | string (uuid) | yes | from BaseDocument |
| tenantId | string | yes | tenant scope |
| userId | string | yes | IAM user `_id` (UUID); logical key with tenantId |
| setting | Mixed (object) | no | `{ [key: string]: any }` — namespaced settings; updated via dot-path `setting.<key>` |
| createdAt/updatedAt | Date | auto | timestamps:true |

**Enums:** none. **Indexes:** `autoIndex:true` only (no explicit/unique index — one doc per user enforced in service by find-or-create on userId). **Relationships:** `userId` → IAM User (not an FK in Mongo).

---

### CustomField (`CustomFields`)
Module: `apps/wms-service/src/libs/modules/custom.field/schema.ts` (model defs in `packages/wms-models/custom.field/`). Purpose: tenant-defined dynamic field **definitions** (the catalog of custom attributes a tenant can attach to WMS documents). Drives dynamic per-tenant fields.

| Field | Type | Req | Notes / Ref |
|-------|------|-----|-------------|
| _id | string | yes | business key, generated `${type}_${name}` lowercased (e.g. `text_hoten`) |
| tenantId | string | yes | tenant scope |
| name | string | yes | display name (validation: max 120, alphanumeric) |
| type | string (ECustomFieldType) | yes | field data type |
| extraData | Mixed (object) | no | type-specific config (see below) |
| createdAt/updatedAt | Date | auto | timestamps:true |

**`extraData` shape (polymorphic by `type`):**
- SELECT: `{ multiple: boolean, options: string[] }` (options max 10, each max 120)
- CHECKBOX / RADIO: `{ options: string[] }`
- NUMBER: `{ min?: number, max?: number }`
- ATTACHMENT: `{ maxCount?, minCount?, filePath?, fileType?: string[], fileSize? }` (fileType ∈ image/jpeg, image/png, application/pdf, .docx, .xlsx MIME)
- others (TEXT, DATE, TIME, DATE_TIME, RANGE_PICKER, PHONE, EMAIL, SWITCH, NOTE, SIGNATURE): no extraData or empty.

**Enums:** `ECustomFieldType` (`packages/wms-models/shared/enum.ts`): TEXT, NUMBER, SELECT, DATE, TIME, DATE_TIME, RANGE_PICKER, CHECKBOX, RADIO, ATTACHMENT, PHONE, EMAIL, SWITCH, NOTE, SIGNATURE. **Indexes:** none explicit (`timestamps` only). **Relationships:** referenced (denormalized) by CustomFieldMapping.customField; cascade — deleting a CustomField deletes its mappings and propagates extraData updates (via `CUSTOM_FIELD_MAPPING_DELETE`/`_UPDATE` broker messages).

---

### CustomFieldMapping (`CustomFieldMappings`)
Module: `apps/wms-service/src/libs/modules/custom.field.mapping/schema.ts` (model defs in `packages/wms-models/custom.field.mapping/`). Purpose: binds a CustomField definition onto a specific WMS document **entity**, with per-binding display/required/ordering rules. This is the table that determines which dynamic fields appear (and as what) on each operation document. Drives per-tenant operation rules.

| Field | Type | Req | Notes / Ref |
|-------|------|-----|-------------|
| _id | string | yes | business key, generated `${entity}_${customFieldId}` lowercased |
| tenantId | string | yes | tenant scope |
| displayName | string | yes | label shown on UI (max 120) |
| displayOnMobile | boolean | no | show on mobile app |
| isAllowMobileModified | boolean | no (default false) | allow editing on mobile |
| displayOnWeb | boolean | no | show on web portal |
| required | boolean | no (default false) | mandatory on the operation |
| entity | string (EEntity) | yes | which WMS document type this binds to |
| customField | sub-doc `RefCustomField` (`_id:false` nested) | yes | **denormalized** copy of the CustomField: `{ _id, name, type (ECustomFieldType), extraData (Mixed) }` |
| isHead | boolean | no | linked-list head marker for ordering |
| next | string | no | `_id` of next mapping in display order (linked list; null/empty = tail) |
| isDisplayOnDocument | boolean | no | show on printed/exported document |
| type | string (ECustomFieldMappingType) | no | FIELD vs SIGNATURE |
| createdAt/updatedAt | Date | auto | timestamps:true |

**Validation rules (command layer, not schema):** cannot have `displayOnMobile=false & isAllowMobileModified=true`; cannot have `displayOnWeb=false & required=true`; `type=SIGNATURE` ⇒ `customField.type=SIGNATURE`; `type=FIELD` ⇒ `customField.type≠SIGNATURE`.

**Enums:** `EEntity`: ReceiptNote, PutAwayNote, Picklist, DeliveryNote. `ECustomFieldMappingType`: FIELD, SIGNATURE. `ECustomFieldType` (nested). **Indexes:** none explicit. **Relationships:** `customField._id` → CustomField (denormalized embed); ordered set via `isHead`/`next` (singly-linked list per `entity`).

---

### Metadata (`Metadatas`)
Module: `apps/wms-service/src/libs/modules/metadata/metadata.schema.ts` (model defs `packages/wms-models/metadata/` + enum `packages/wms-models/shared/metadata/enum.ts`). Purpose: tenant-scoped reference/lookup lists (UOMs, product types, warehouse types, labels) with bilingual labels and ordering. Drives per-tenant configurable enumerations.

| Field | Type | Req | Notes / Ref |
|-------|------|-----|-------------|
| _id | string (uuid) | yes | from BaseDocument |
| tenantId | string | yes | tenant scope |
| vi | string | yes | Vietnamese label |
| en | string | yes | English label |
| type | string (EMetadataType) | yes | which list this row belongs to |
| system | boolean | yes | system-managed (immutable / undeletable if true) |
| abr | string | no | abbreviation |
| priority | number | no | sort priority |
| group | string | no | grouping key |
| no | number | yes | sequence number within type |
| createdAt/updatedAt | Date | auto | timestamps:true |

**Enums:** `EMetadataType`: ProductUOM, ProductType, WarehouseType, Label, ComboUOM. **Indexes:** `autoIndex:true` only (no explicit/unique). **Relationships:** referenced by Product (UOM/type), WarehouseZone/Location (warehouse type), Label printing; usage is checked before delete (broker `PRODUCT_CHECK_METADATA`). `/re-sync` regenerates default metadata and creates INBOUND/DAMAGED zones.

---

### Configuration (`Configurations`)
Module: `apps/wms-service/src/libs/modules/configuration/schema.ts` (model defs `packages/wms-models/configuration/`). Purpose: single per-tenant operation-rules document governing inbound/outbound suggestion behavior and process auto-completion. Drives per-tenant operation rules.

| Field | Type | Req | Notes / Ref |
|-------|------|-----|-------------|
| _id | string (uuid) | yes | from BaseDocument; one doc per tenant |
| tenantId | string | yes | tenant scope |
| inbound | sub-doc `InboundConfig` (`_id:false`) | no | inbound placement rules (below) |
| outbound | sub-doc `OutboundConfig` (`_id:false`) | no | outbound suggestion flags (below) |
| process | sub-doc `ProcessConfig` (`_id:false`) | no | workflow auto-complete flags (below) |
| createdAt/updatedAt | Date | auto | timestamps:true |

**`inbound` (InboundConfig):**
- `allowDiverseSKUsInSameLocation`: Mixed `{ enable: boolean, maxSKUsInSameLocation: number, allowMixedCustomerSKUsInSameLocation: boolean }`
- `allowMixedReceivedDateInSameLocation`: boolean
- `allowMixedExpiryDateInSameLocation`: boolean
- `autosuggestNearSKULocations`: Mixed `{ enable: boolean, setSuggestionByLatestLocation: boolean, maxSuggestion: number }`
- `autosuggestSameSKULocations`: Mixed `{ enable: boolean, setSuggestionByLatestLocation: boolean, maxSuggestion: number }`

**`outbound` (OutboundConfig):** `autosuggestLowQTYLocations` (bool), `autosuggestGreaterOrEqualQTYLocations` (bool), `autosuggestLocationsContainSKU` (bool).

**`process` (ProcessConfig):** `autoCreateDeliveryNote` (bool — creates & auto-completes DN), `autoCompletePickList` (bool), `autoCompleteReceiptNote` (bool), `autoCompletePutAway` (bool — also creates STORAGE zone if missing).

**Enums:** none (all boolean/number flags). **Indexes:** none explicit. **Relationships:** consumed by inbound/outbound/put-away/picklist workflow engines. Created at tenant init via `GenerateDefaultConfigurationCommand` (all flags default false).

---

### Migration (`Migrations`)
Module: `apps/wms-service/src/libs/modules/migration/schema.ts` (interface/enum in `base-models`). Purpose: tracks data-migration runs (per name + entity) so each migration executes once per tenant; supports idempotent start/complete.

| Field | Type | Req | Notes / Ref |
|-------|------|-----|-------------|
| _id | string (uuid) | yes | from BaseDocument |
| tenantId | string | yes | tenant scope |
| name | string | yes | migration identifier (e.g. task date) |
| entity | string | yes | target entity / ModelToken |
| data | Mixed | no | arbitrary migration state |
| status | string (EMigrationStatus) | yes | IN_PROGRESS \| COMPLETED |
| createdAt/updatedAt | Date | auto | timestamps:true, autoIndex:true |

**Enums:** `EMigrationStatus`: IN_PROGRESS, COMPLETED. **Indexes:** **unique** `{ name: 1, entity: 1 }` — guarantees one migration per (name, entity) within a tenant DB (duplicate-prevention; `checkAllowStartMigration` returns false if a record already exists). **Relationships:** none (control/bookkeeping table).

---

## Integration / Event Consumers

These NestJS microservice controllers own no HTTP routes (except where noted); they handle broker **events** (fire-and-forget, `@BrokerEvent`/`generateEventName(...)`) and **messages** (RPC request/response, `@BrokerMessage`, `WMS_BROKER.message.*`). Only the `migration` module owns a schema (above).

### consumer.oms — events from OMS service
Module `apps/.../consumer.oms/`. Purpose: ingest OMS order/product changes into WMS.
- `InboundOrderController` — event `generateEventName(OMS_SERVICE, InboundOrder)`: on `OMS_SERVICE_SENT` create inbound order (with partner ref); on `OMS_SERVICE_CANCEL` cancel it.
- `OutboundOrderController` — event `generateEventName(OMS_SERVICE, OutboundOrder)`: on `OMS_SERVICE_SENT`/`OMS_SERVICE_CHANGE_WAREHOUSE` (status PENDING) create outbound order (B2B_BATCH → `CreateBatchOrderCommand`); `OMS_SERVICE_CANCEL` cancel; `OMS_SERVICE_3PL_ORDER_CREATED` set 3PL ref.
- `ProductController` — event `generateEventName(OMS_SERVICE, Product)`: on `PRODUCT_UPDATE` propagate product to all connected WMS tenants.
- `ReportController` — RPC messages `INVENTORY_REPORT_EXPIRY_DATE_FOR_OMS`, `INVENTORY_EXPORT_EXPIRY_DATE_FOR_OMS`: return / export inventory expiry report to OMS.

### consumer.wms — WMS self-emitted events (intra-service orchestration)
Module `apps/.../consumer.wms/`. Purpose: react to WMS domain events to cascade order/inventory/zone state.
- `DeliveryNoteController` — `generateEventName(WMS_SERVICE, DeliveryNote)`: `WMS_SERVICE_DELIVERY_NOTE_NEW` → hand-over outbound orders.
- `InventoryPeriodController` — events `INVENTORY_PERIOD_CREATE` (create period), `DRAFT_CHECKING_REMOVE` (remove draft checkings). Triggered by cron.
- `MigrationController` — events `MIGRATION_REQUIRE_START` (fetch all WMS tenants, fan out `MIGRATION_PER_TENANT`) and `MIGRATION_PER_TENANT` (run PutAway, WarehouseZone, InventoryTransaction, WarehouseLocation, Product, Metadata, CustomFieldMapping, CustomField, OutboundOrder migration pipelines).
- `OutboundOrderController` — `WMS_SERVICE_PICKING` → `MakeBatchOrderInProgressCommand` if batch.
- `PackingController` — `generateEventName(WMS_SERVICE, Packing)`: `WMS_SERVICE_PACKING_NEW`→ order PACKING; `WMS_SERVICE_PACKING_COMPLETED`→ order PACKED.
- `PicklistController` — `WMS_SERVICE_PICKLIST_CONFIRM` → mark orders PICKED.
- `ProductController` — event `PRODUCT_REQUIRE_SYNC` → `SyncFromOmsProductCommand`.
- `PutAwayController` — `WMS_SERVICE_PUT_AWAY_IN_PROGRESS`→ inbound IN_PROGRESS; `WMS_SERVICE_PUT_AWAY_COMPLETED`→ inbound COMPLETED.
- `ReceiptNoteController` — `generateEventName(WMS_SERVICE, ReceiptNote)`: mostly inactive/commented.
- `WarehouseLocationController` — `generateEventName(WMS_SERVICE, WarehouseLocation)`: resolves pipeline, no active logic.
- `WarehouseZoneController` — `ZONE_CREATE` (special zones INBOUND/OUTBOUND/STORAGE/DAMAGED/PACKING → `CreateLocationFromSpecialZoneCommand`); `ZONE_DELETE` → delete zone locations.

### consumer.iam — events from IAM service
Module `apps/.../consumer.iam/`. Purpose: bootstrap WMS tenant on project creation; create partners on project connection.
- `ProjectController` — `generateEventName(IAM_SERVICE, Project)`: on `PROJECT_CREATED` (WMS app) initialize tenant — generate Metadata, `GenerateCustomFieldCommand`, `GenerateCustomFieldMappingCommand`, create 5 system zones (INBOUND/OUTBOUND/STORAGE/DAMAGED/PACKING), `GenerateDefaultConfigurationCommand`.
- `ProjectConnectController` — `generateEventName(IAM_SERVICE, ProjectConnect)`: on `PROJECT_CONNECTED`, when one side is OMS and other WMS → `CreatePartnerCommand` (OMS project → Partner).

### consumer.platform — events from Platform service
Module `apps/.../consumer.platform/`. Purpose: maintain partner records from warehouse contracts.
- `WarehouseContractController` — events `WAREHOUSE_CONTRACT_CREATED` (derive tenant from provider company + warehouse no, `createPartnerFromExternal`, retry on fail) and `WAREHOUSE_CONTRACT_DELETED` (`disconnectPartnerFromPlatform`).
- `CompanyController` — handlers (`COMPANY_SAAS_WMS_UPDATED`, `WAREHOUSE_APPROVED`) all commented out / inactive.

### consumer.message — RPC message handlers (request/response)
Module `apps/.../consumer.message/`. Purpose: expose WMS data to other services synchronously over `WMS_BROKER.message.*`.
- CustomFieldMapping: `CUSTOM_FIELD_MAPPING_DELETE`, `CUSTOM_FIELD_MAPPING_UPDATE`.
- InboundOrder: `INBOUND_ORDER_GET`, `INBOUND_ORDER_CREATE_FROM_OMS`.
- Inventory: `INVENTORY_LIST_FOR_OMS`, `INVENTORY_LIST_FOR_OMS_V2`, `INVENTORY_SUMMARY`, `INVENTORY_REPORT_FOR_OMS`, `INVENTORY_REPORT_FOR_OMS_WO_PAGING`.
- OutboundOrder: `OUTBOUND_ORDER_GET`, `OUTBOUND_ORDER_CREATE_FROM_OMS`.
- Picklist: `PICK_LIST`. Product: `PRODUCT_GET`, `PRODUCT_CHECK_METADATA`. PutAway: `PUT_AWAY_LIST`. ReceiptIssue: `RECEIPT_ISSUE_LIST`. ReceiptNote: `RECEIPT_NOTE_LIST`, `RECEIPT_NOTE_LIST_ACTIVITIES`. WarehouseLocation: `WAREHOUSE_LOCATION_GET`, `WAREHOUSE_LOCATION_COUNT`.

### cron.job — scheduled jobs
Module `apps/.../cron.job/service.ts`. Purpose: periodic fan-out to all WMS tenants (Redis lock guards concurrency; tenants fetched via `IAM_BROKER.message.ORGANIZATION_ALL_WITH_PROJECT`). Timezone Asia/Ho_Chi_Minh.
- `createInventoryPeriod` — `@Cron EVERY_DAY_AT_1AM`; lock `INVENTORY_PERIOD_CREATE_TASK` (60s); emits `WMS_BROKER.event.INVENTORY_PERIOD_CREATE` per tenant.
- `removeDafChecking` — `@Cron EVERY_30_MINUTES`; lock `DRAFT_CHECKING_REMOVE_TASK` (60s); emits `WMS_BROKER.event.DRAFT_CHECKING_REMOVE` per tenant.

### migration — migration state + commands
Module `apps/.../migration/`. Purpose: owns `Migrations` collection (above). Commands `StartMigrationCommand` (creates IN_PROGRESS record if (name,entity) not present — duplicate prevention) and `CompleteMigrationCommand` (sets COMPLETED). Invoked by the `consumer.wms` MigrationController pipelines. No HTTP controller.
