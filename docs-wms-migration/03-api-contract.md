# WMS API Contract

> Source: NestJS controllers in `apps/wms-service/src/libs/modules/*/(mobile.)controller.ts`. All responses use the `IResponse<T>` envelope; lists use `PaginateResponse<T>`. Auth via JWT in `Authorization` (no `Bearer` prefix) + `X-TENANT-ID` header. Permissions are `EWMSPermissionCode`; `@Permissions([])` = authenticated-only. Many modules expose both a Web and a Mobile controller.

---

# Master Data & Warehouse

# Master-Data & Warehouse Domain — API Contract

Service: `apps/wms-service`. All controllers below use the **`@PartnerAuth(tag)`** decorator unless noted, which applies: `PartnerAuthGuard` (JWT/`Authorization` security) + `ThrottlerBehindProxyGuard`, and requires headers **`X-TENANT-ID`** (company/warehouse number), **`locale`** (vi/en), **`timezone`** (e.g. `+07`). Tenant is taken from `X-TENANT-ID`; `tenancy-mongoose` scopes all queries to that tenant.

**Permissions:** `@Permissions([EWMSPermissionCode.X])` from `iam-models/lib/permission`, checked by the guard. `@Permissions([])` ⇒ authenticated but no specific permission required.

**Common request envelope** — list endpoints take `ListDto` (`apps/wms-service/src/libs/dto/list.dto.ts`): `{ sort?:{sortBy,sortType}, paging?:{currentPage,pageSize}, search?:string, selects?:string[], join?:string[], filter?:{...} }`. **Response envelope** — `IResponse<T>` = `{ code/message, data:T }` via `resOk(...)`. List responses wrap `PaginateResponse<T>` = `{ data:T[], paging:{...} }`.

---

### Product — Web API (base path `/products`)
Controller: `product/product.controller.ts`. Auth: `@PartnerAuth('WEB Product')`. No create/update/delete — products are synced from OMS.

| Method | Path | Permission | Request (key fields) | Response | Description |
|--------|------|-----------|----------------------|----------|-------------|
| POST | /products/export | ITEM_ACCESS | `ListProductDto` (filter: groupId, productTypeId(s), customerId(s), outboundMethods[], groupIds) | `IResponse<any[][]>` | Export filtered products as rows |
| POST | /products/list | ITEM_ACCESS | `ListProductDto` | `IResponse<PaginateResponse<Product>>` | Paginated product list |
| GET | /products/:id | ITEM_ACCESS | path `id` | `IResponse<Product>` | Get product by _id |
| POST | /products/detail | ITEM_ACCESS | `ProductDetailFilterDto` `{no?, barcode?}` | `IResponse<Product>` | Lookup single product by no/barcode |

### Product — Mobile API (base path `/mobile/products`)
Controller: `product/product.mobile.controller.ts`. Auth: `@PartnerAuth('MOBILE Product')`.

| Method | Path | Permission | Request (key fields) | Response | Description |
|--------|------|-----------|----------------------|----------|-------------|
| POST | /mobile/products/detail | ITEM_ACCESS | `ProductDetailFilterDto` `{no?, barcode?}` | `IResponse<Product>` | Lookup product by no/barcode (scanning) |

---

### ProductGroup — Web API (base path `/product-groups`)
Controller: `product.group/product.group.controller.ts`. Auth: `@PartnerAuth('WEB Product Group')`. All handlers `@Permissions([])` (auth only).

| Method | Path | Permission | Request (key fields) | Response | Description |
|--------|------|-----------|----------------------|----------|-------------|
| POST | /product-groups | (none) | `ProductGroupDto` `{name(≤200), customer:RefPartner}` (tenantId/no/status server-set) | `IResponse<ProductGroup>` | Create group |
| PUT | /product-groups/:id | (none) | path `id` + `ProductGroupDto` | `IResponse<ProductGroup>` | Update group |
| POST | /product-groups/list | (none) | `ListProductGroupDto` (filter: status, customerId(s), isFilterIncludeEmptyCustomerIds) | `IResponse<PaginateResponse<ProductGroup>>` | Paginated list |
| POST | /product-groups/all | (none) | `ListProductGroupDto` | `IResponse<ProductGroup[]>` | All groups (no paging) |
| GET | /product-groups/:id | (none) | path `id` | `IResponse<ProductGroup>` | Get by id (404 if missing) |
| DELETE | /product-groups/:id | (none) | path `id` | `IResponse<boolean>` | Delete group |

---

### Partner — Web API (base path `/partners`)
Controller: `partner/partner.controller.ts`. Auth: `@PartnerAuth('WEB Partner')`.

| Method | Path | Permission | Request (key fields) | Response | Description |
|--------|------|-----------|----------------------|----------|-------------|
| POST | /partners | PARTNER_CREATE | `PartnerDto` `{general{types[],companyName,tax,companyPhone,companyEmail,officeAddress}, registered?, contact?, bank?, certs?, status}` | `IResponse<Partner>` | Create partner (no/tenantId/_id server-set) |
| PUT | /partners/:id | PARTNER_UPDATE | path `id` + `UpdatePartnerDto` | `IResponse<Partner>` | Update partner |
| POST | /partners/list | PARTNER_ACCESS | `ListPartnerDto` (filter: partnerType, status) | `IResponse<PaginateResponse<Partner>>` | Paginated list |
| GET | /partners/:id | PARTNER_ACCESS | path `id` | `IResponse<Partner>` | Get by id (404 if missing) |
| DELETE | /partners/:id | PARTNER_DELETE | path `id` | `IResponse<boolean>` | Delete partner |

### Partner — Mobile API (base path `/mobile/partners`)
Controller: `partner/partner.mobile.controller.ts`. Auth: `@PartnerAuth('MOBILE Partner')` (class-level `@Permissions([])`).

| Method | Path | Permission | Request (key fields) | Response | Description |
|--------|------|-----------|----------------------|----------|-------------|
| POST | /mobile/partners/list | PARTNER_ACCESS | `ListPartnerDto` | `IResponse<PaginateResponse<Partner>>` | Paginated list |

---

### Label — Web API (base path `/labels`)
Controller: `label/label.controller.ts`. Auth: `@PartnerAuth('WEB Label')`. All `@Permissions([])` (auth only).

| Method | Path | Permission | Request (key fields) | Response | Description |
|--------|------|-----------|----------------------|----------|-------------|
| POST | /labels | (none) | `LabelDto` `{name, color, entity:EEntity}` | `IResponse<Label>` | Create label |
| POST | /labels/list | (none) | `ListLabelDto` (filter: entity) | `IResponse<PaginateResponse<Label>>` | Paginated list |
| GET | /labels/:id | (none) | path `id` | `IResponse<Label>` | Get by id (404 if missing) |
| PUT | /labels/:id | (none) | path `id` + `LabelDto` | `IResponse<Label>` | Update label |
| DELETE | /labels/:id | (none) | path `id` | (label delete result) | Remove label |

---

### WarehouseZone — Web API (base path `/warehouse-zones`)
Controller: `warehouse.zone/controller.ts`. Auth: `@PartnerAuth('WEB Warehouse Zone')`. Uses Mediator (CQRS) + pipeline. Row/column/level handlers are `@Permissions([])`.

| Method | Path | Permission | Request (key fields) | Response | Description |
|--------|------|-----------|----------------------|----------|-------------|
| POST | /warehouse-zones | LOCATION_CREATE | `WarehouseZoneDto` `{prefix, type, row, column, level(if RACK), binCount?, function, name, dimension?, labels?, capacity*?, separatorLocationSymbol?, isUsedZonePrefix?, defaultRowName?}` | `IResponse<WarehouseZone>` | Create zone (auto-generates child locations) |
| POST | /warehouse-zones/list | LOCATION_ACCESS | `ListWarehouseZoneDto` (filter: function, functions[], system) | `IResponse<PaginateResponse<WarehouseZoneAggregate>>` | Paginated zone list w/ aggregates |
| GET | /warehouse-zones/:id | LOCATION_ACCESS | path `id` | `IResponse<WarehouseZone>` | Get zone by id |
| PUT | /warehouse-zones/:id | LOCATION_UPDATE | path `id` + `WarehouseZoneUpdateDto` (all fields optional) | `IResponse<WarehouseZone>` | Update zone |
| DELETE | /warehouse-zones/:id | LOCATION_DELETE | path `id` | `IResponse<boolean>` | Delete zone (cascades to its locations) |
| POST | /warehouse-zones/list-recommend-pick-list | LOCATION_ACCESS | `ListWarehouseZonePicklistRecommendDto` (filter: picklist-recommend fields) | `IResponse<PaginateResponse<WarehouseZoneRecommendAggregate>>` | Zones recommended for picking |
| POST | /warehouse-zones/list-recommend-put-away | LOCATION_ACCESS | `ListWarehouseZonePutAwayRecommendDto` | `IResponse<PaginateResponse<WarehouseZoneRecommendAggregate>>` | Zones recommended for put-away |
| POST | /warehouse-zones/:id/rows | (none) | path `id` + `CreateWarehouseZoneRowReqDto` `{type, column?(RACK), level?(RACK), capacity*?, labels?, dimension?, remark?, rowName?}` | `IResponse<WarehouseLocation[]>` | Add a row of locations |
| POST | /warehouse-zones/:id/columns | (none) | path `id` + `CreateWarehouseZoneColReqDto` `{type, createAtRow?}` | `IResponse<WarehouseLocation[]>` | Add a column of locations |
| POST | /warehouse-zones/:id/levels | (none) | path `id` + `CreateWarehouseZoneLevelReqDto` `{createAtRow}` | `IResponse<WarehouseLocation[]>` | Add a level of locations |
| PUT | /warehouse-zones/:id/rows/:rowId | (none) | path `id`,`rowId`(num) + `UpdateWarehouseZoneRowReqDto` `{rowName}` | `IResponse<WarehouseLocation[]>` | Rename row (updates child location no/names) |
| PUT | /warehouse-zones/:id/columns/:columnId | (none) | path `id`,`columnId`(num) + `UpdateFloorWarehouseZoneColReqDto` `{colName}` | `IResponse<WarehouseLocation[]>` | Rename FLOOR-zone column |
| PUT | /warehouse-zones/:id/rows/:rowId/columns/:columnId | (none) | path `id`,`rowId`,`columnId`(num) + `UpdateFloorWarehouseZoneColReqDto` `{colName}` | `IResponse<WarehouseLocation[]>` | Rename RACK-zone column |
| PUT | /warehouse-zones/:id/rows/:rowId/levels/:levelId | (none) | path `id`,`rowId`,`levelId`(num) + `UpdateWarehouseZoneLevelReqDto` `{levelName}` | `IResponse<WarehouseLocation[]>` | Rename level |

(No mobile controller for zones.)

---

### WarehouseLocation — Web API (base path `/warehouse-locations`)
Controller: `warehouse.location/controller.ts`. Auth: `@PartnerAuth('WEB Warehouse Location')`. Mediator + pipeline.

| Method | Path | Permission | Request (key fields) | Response | Description |
|--------|------|-----------|----------------------|----------|-------------|
| POST | /warehouse-locations | LOCATION_CREATE | `WarehouseLocationDto` `{zone:RefEntity, location:{row,column,level?,bin?,names...}, status, dimension?, labels?, capacity*?, customer?, remark?}` | `IResponse<WarehouseLocation>` | Create a single location |
| POST | /warehouse-locations/list | LOCATION_ACCESS | `ListWarehouseLocationDto` (filter: zoneId, zoneNo, status, statuses[], labelId, functions[], isLoaded, ignoreSpecialZone, ignoreLocationIds[]) | `IResponse<PaginateResponse<WarehouseLocation>>` | Paginated detailed list |
| POST | /warehouse-locations/list-recommend | LOCATION_ACCESS | `ListWarehouseLocationWRecommendDto` (filter: itemNo, itemExpiry?, receiptNo?, ignoreSpecialZone?) | `IResponse<PaginateResponse<WarehouseLocation & {block:string[]}>>` | Locations recommended for an item (put-away) |
| POST | /warehouse-locations/recommend-picklist | LOCATION_ACCESS | `RecommendPicklistLocationRequestDto` (filter: itemNo, itemExpiry?, itemReceived?) | `IResponse<RecommendPicklistLocationResponse[]>` | Picking recommendation by item |
| POST | /warehouse-locations/all | LOCATION_ACCESS | `ListWarehouseLocationDto` (requires filter.zoneNo or zoneId, else ValidationError) | `IResponse<WarehouseLocation[]>` | All locations in a zone |
| GET | /warehouse-locations/:id | LOCATION_ACCESS | path `id` | `IResponse<WarehouseLocation>` | Get location by id |
| GET | /warehouse-locations/:id/items | LOCATION_ACCESS | path `id`, query `checkPicking?:boolean` | `IResponse<ItemsByLocation[]>` | Items currently in location |
| PUT | /warehouse-locations/:id | LOCATION_UPDATE | path `id` + `WarehouseLocationUpdateDto` (status AVAILABLE/UNAVAILABLE, location.binName, customer?, dimension?, labels?, capacity*?, remark?) | `IResponse<WarehouseLocation>` | Update location |
| DELETE | /warehouse-locations/:id | LOCATION_DELETE | path `id` | `IResponse<ItemDeletedResponse>` | Delete location |
| POST | /warehouse-locations/all-details | LOCATION_ACCESS | `ListWarehouseLocationDto` (requires zoneNo/zoneId) | `IResponse<WarehouseLocationDetails[]>` | All locations in zone w/ loaded weight/volume + item details |

### WarehouseLocation — Mobile API (base path `/mobile/warehouse-locations`)
Controller: `warehouse.location/mobile.controller.ts`. Auth: `@PartnerAuth('MOBILE Warehouse Location')`.

| Method | Path | Permission | Request (key fields) | Response | Description |
|--------|------|-----------|----------------------|----------|-------------|
| POST | /mobile/warehouse-locations/detail | LOCATION_ACCESS | `WarehouseLocationNoDto` `{no}` | `IResponse<WarehouseLocation>` | Lookup location by no (scanning) |
| POST | /mobile/warehouse-locations/list | LOCATION_ACCESS | `ListWarehouseLocationDto` | `IResponse<PaginateResponse<WarehouseLocation>>` | Paginated detailed list |
| POST | /mobile/warehouse-locations/list-recommend | LOCATION_ACCESS | `ListWarehouseLocationWRecommendDto` | `IResponse<PaginateResponse<WarehouseLocation & {block:string[]}>>` | Put-away recommendation |
| POST | /mobile/warehouse-locations/all | LOCATION_ACCESS | `ListWarehouseLocationDto` (requires zoneNo/zoneId) | `IResponse<WarehouseLocation[]>` | All locations in a zone |
| GET | /mobile/warehouse-locations/:id/items | LOCATION_ACCESS | path `id` | `IResponse<ItemsByLocation[]>` | Items in location |

---

### Warehouse — Web API (base path `/warehouses`)
Controller: `warehouse/warehouse.controller.ts`. Auth: `@PartnerAuth('WEB Warehouse')` **with `@IsCheckTenant(false)`** (tenant header not enforced — this lists all warehouses the user can access). No own collection; reads IAM projects via broker.

| Method | Path | Permission | Request (key fields) | Response | Description |
|--------|------|-----------|----------------------|----------|-------------|
| POST | /warehouses/all | (none) | empty body; uses authenticated user from metrics | `IResponse<WarehouseForUser[]>` | List warehouses (IAM WMS projects) for the current user; mapped from `ProjectAggregate` |

**Notes:** `WarehouseService.getAllByCompanyIdV2(companyId, metrics)` is a service method (not HTTP-exposed here) that lists WMS projects for an org via `IAM_BROKER.PROJECT_ALL_FOR_ORG`. The warehouse identity itself lives in the IAM service; in WMS a warehouse == `tenantId`.

### Counter — no API
Module `counter` has no controller (write-only repository used internally to mint sequential `no` codes). Not externally reachable.


---

# Inventory & Stock Control

# Inventory & Stock-Control Domain — API Surface

WMS service. All controllers are NestJS, decorated `@PartnerAuth('<label>')` at the class level — this enforces partner/tenant authentication and supplies `MetricService` (tenant, user, locale). Method-level `@Permissions([...])` lists `EWMSPermissionCode` codes required; `@Permissions([])` = authenticated but no specific permission; **absent decorator** = no permission gate (class auth only). Responses are wrapped `IResponse<T>` (`{ code, message, data }`).

Modules with **no controller** (mediator/query/cron-driven only): `inventory.trans`, `inventory.period`. They expose no HTTP API.

---

### Inventory — Web API (base path `/inventories`)
Controller: `apps/wms-service/src/libs/modules/inventory/controller.ts`. Auth: `@PartnerAuth('WEB Inventory')`. These are **stock calculation/recommendation** endpoints (no CRUD — Inventory rows are mutated only via internal commands). All read-style POSTs.

| Method | Path | Permission | Request (key fields) | Response | Description |
|--------|------|-----------|----------------------|----------|-------------|
| POST | `/inventories/all/waiting-import` | `[]` | `{ items: [{no, packageHUId}] }` | `InventoryWaitingImport[]` | Qty awaiting put-away (sum incomplete receipts). |
| POST | `/inventories/all/waiting-export` | `[]` | `{ items }` | `InventoryWaitingExport[]` | Qty awaiting outbound (incomplete outbound orders). |
| POST | `/inventories/all/at-point` | `[]` | `{ items }` | `InventoryAtPoint[]` | Current on-hand at point in time (period snapshot + trans since), with per-location breakdown. |
| POST | `/inventories/all/total` | `[]` | `{ items }` | `InventoryTotal[]` | at-point + waiting-import (no locations). |
| POST | `/inventories/transfer-request` | `[]` | `ListInventoryTransferRequestDto` (ListDto + `filter`) | `PaginateResponse<InventoryTransferResponse>` | Stock available for a transfer request (via `CalcTransferNoteQuery`). |
| POST | `/inventories/adjust-requests` | `[]` | `ListInventoryAdjustRequestDto` (ListDto + `filter`) | `PaginateResponse<InventoryAdjustResponse>` | Stock available for an adjust request (same query). |
| POST | `/inventories/recommend-pickup` | `[]` | `{ item: {no, packageHUId, quantity, ...} }` | `InvRecommendPickupResponse[]` | FEFO/FIFO pick-location recommendation (+ zone). |
| POST | `/inventories/recommend-putaway-by-zone` | `[]` | `{ item:{no,expiryDate}, receiptNo, zoneNo }` | `PutAwayRecommendByZone[]` | Recommend put-away locations within a zone. |
| POST | `/inventories/recommend-picklist-by-zone` | `[]` | `{ zoneId, no, packageHUId, picklistId, orderId, period? }` | `PicklistRecommendByZone[]` | Recommend picklist locations within a zone. |

### Inventory — Mobile API (base path `/mobile/inventories`)
Controller: `apps/wms-service/src/libs/modules/inventory/mobile.controller.ts`. Auth: `@PartnerAuth('MOBILE Inventory')`. Subset of the web endpoints.

| Method | Path | Permission | Request (key fields) | Response | Description |
|--------|------|-----------|----------------------|----------|-------------|
| POST | `/mobile/inventories/all/at-point` | `[]` | `{ items }` | `InventoryAtPoint[]` | On-hand at point. |
| POST | `/mobile/inventories/all/total` | `[]` | `{ items }` | `InventoryTotal[]` | at-point + waiting-import. |
| POST | `/mobile/inventories/transfer-request` | `[]` | `ListStockRequestDto` (ListDto + `filter:{itemNo,locationNo}`) | `PaginateResponse<InventoryTransferResponse>` | Stock for transfer request. |
| POST | `/mobile/inventories/adjust-requests` | `[]` | `ListStockRequestDto` | `PaginateResponse<InventoryAdjustResponse>` | Stock for adjust request. |
| POST | `/mobile/inventories/recommend-pickup` | `[]` | `{ item:{no,packageHUId,quantity} }` | `InvRecommendPickupResponse[]` | Pick recommendation. |

---

### AdjustRequest — Web API (base path `/adjust-requests`)
Controller: `apps/wms-service/src/libs/modules/adjust.request/controller.ts`. Auth: `@PartnerAuth('WEB Adjust Request')`. No mobile controller.

| Method | Path | Permission | Request (key fields) | Response | Description |
|--------|------|-----------|----------------------|----------|-------------|
| POST | `/adjust-requests` | `STOCKADJUSTMENT_CREATE` | `AdjustRequestDto`: `items[]` (`no, packageHU, location{_id,no}, adjustType, adjustQuantity, reason, adjustExpiryDate, inventoryId, cbm?, systemQuantity?, finalQuantity?, remark?≤200, attachments?`), `general?{remark?≤200, attachments?≤3}` | `AdjustRequest` | Create adjustment; in a transaction generates `no` (counter), sets tenant/createdBy, and per item emits `IncreaseInventoryCommand` (ADJUST_IN/OUT) → InventoryTrans + Inventory mutation. |
| POST | `/adjust-requests/list` | `STOCKADJUSTMENT_ACCESS` | `ListAdjustRequestDto` (ListDto): `search?`, `filter?{createdAt{from,to}?, createdByIds?[], adjustType?}`, paging/sort/selects | `PaginateResponse<AdjustRequest>` | Paginated list. search = regex on `no`/`items.name`/`items.sku`. |
| GET | `/adjust-requests/:id` | `STOCKADJUSTMENT_ACCESS` | path `id` | `AdjustRequest` | Detail; items enriched from Product (grossWeight, dimension, attachment). |

---

### TransferRequest — Web API (base path `/transfer-request`)
Controller: `apps/wms-service/src/libs/modules/transfer.request/controller.ts`. Auth: `@PartnerAuth('WEB Transfer Request')`.

| Method | Path | Permission | Request (key fields) | Response | Description |
|--------|------|-----------|----------------------|----------|-------------|
| POST | `/transfer-request` | `STOCKTRANSFER_CREATE` | `TransferRequestDto`: `items[]` (`_id,no,name,sku,packageHU,location{_id,no,quantity},newLocations[{_id,no,quantity}],inventoryId,itemExpiryDate?,attachment?`), `remark?`, `attachments?[]` | `TransferRequest` | Create transfer; in a transaction generates `no`, then per item emits `TRANSFER_OUT` from source + `TRANSFER_IN` per destination (validates source≠dest). |
| POST | `/transfer-request/list` | `STOCKTRANSFER_ACCESS` | `ListTransferRequestDto`: `search?`, `filter?{createdAt?, createdByIds?[]}`, paging/sort/selects | `PaginateResponse<TransferRequest>` | Paginated list; search regex on `no`/`items.name`/`items.sku`. |
| GET | `/transfer-request/:id` | `STOCKTRANSFER_ACCESS` | path `id` | `TransferRequestDetail` | Detail; items enriched with Product `general`. |

### TransferRequest — Mobile API (base path `/mobile/transfer-request`)
Controller: `apps/wms-service/src/libs/modules/transfer.request/mobile.controller.ts`. Auth: `@PartnerAuth('MOBILE Transfer Request')`. Identical handlers; **create uses a different permission**.

| Method | Path | Permission | Request | Response | Description |
|--------|------|-----------|---------|----------|-------------|
| POST | `/mobile/transfer-request` | `SETTINGS_CREATE` | `TransferRequestDto` | `TransferRequest` | Create transfer (mobile). Note non-obvious permission `SETTINGS_CREATE`. |
| POST | `/mobile/transfer-request/list` | `STOCKTRANSFER_ACCESS` | `ListTransferRequestDto` | `PaginateResponse<TransferRequest>` | List. |
| GET | `/mobile/transfer-request/:id` | `STOCKTRANSFER_ACCESS` | path `id` | `TransferRequestDetail` | Detail. |

---

### UnitLoad — Web API (base path `/unit-loads`)
Controller: `apps/wms-service/src/libs/modules/unit.load/controller.ts`. Auth: `@PartnerAuth('WEB Unit load')`. **No `@Permissions` on any handler** — class auth only.

| Method | Path | Permission | Request (key fields) | Response | Description |
|--------|------|-----------|----------------------|----------|-------------|
| POST | `/unit-loads` | (none) | `CreateUnitLoadsReqDto`: `prefix` (string), `number` (1–10), `name?` (deprecated) | `UnitLoad[]` | Batch-create `number` unit loads with `prefix`. |
| PUT | `/unit-loads/:id` | (none) | path `id`; `EditUnitLoadReqDto`: `name?` | `UnitLoad` | **@deprecated** edit. |
| GET | `/unit-loads/:id` | (none) | path `id` | `UnitLoad` | Get detail. |
| POST | `/unit-loads/list` | (none) | `ListUnitLoadReqDto` (ListDto / PaginateRequest) | `PaginateResponse<UnitLoad>` | Paginated list. |
| DELETE | `/unit-loads/:id` | (none) | path `id` | `Boolean` | Delete unit load. |

### UnitLoad — Mobile API (base path `/mobile/unit-loads`)
Controller: `apps/wms-service/src/libs/modules/unit.load/mobile.controller.ts`. Auth: `@PartnerAuth('MOBILE Unit load')`. No `@Permissions`.

| Method | Path | Permission | Request (key fields) | Response | Description |
|--------|------|-----------|----------------------|----------|-------------|
| POST | `/mobile/unit-loads/search-first` | (none) | `SearchFirstDto`: `no` (string) | `UnitLoad` | Find first unit load by number. |
| POST | `/mobile/unit-loads/all` | (none) | `ListUnitLoadMobileReqDto` (PaginateRequest) | `UnitLoad[]` | List all/filtered (array, not paginated wrapper). |

---

### Point — Web API (base path `/points`)
Controller: `apps/wms-service/src/libs/modules/point/point.controller.ts`. Auth: `@PartnerAuth('WEB Point')`.

| Method | Path | Permission | Request (key fields) | Response | Description |
|--------|------|-----------|----------------------|----------|-------------|
| POST | `/points` | `[]` | `PointDto`: `address` (enriched), `customer?{_id,name,no}`, `contact?{name?,mobile?}`, `location?{type,coordinates}`, `iataCode?` (tenantId set from metrics) | `Point` | Create point. |
| POST | `/points/list` | `[]` | `ListPointDto` (ListDto): `filter?{customer?, types?[POD/POL], locationCoordinates?[lon,lat], locationMaxDistance?(m)}`, `search?`, paging/sort/selects | `PaginateResponse<Point>` | List with geospatial `$geoWithin/$center` + name regex search. |
| GET | `/points/:id` | `[]` | path `id` | `Point` | Get by id (404 if missing). |
| PUT | `/points/:id` | `[]` | path `id`; `PointDto` | `Point` | Update point. |
| DELETE | `/points/:id` | (none) | path `id` | (service result) | Delete point. (No `@Permissions` decorator.) |

---

### Storage — Web API (base path `/storages`)
Controller: `apps/wms-service/src/libs/modules/storage/controller.ts`. Auth: `@PartnerAuth('WEB Storage')`. No DB collection.

| Method | Path | Permission | Request (key fields) | Response | Description |
|--------|------|-----------|----------------------|----------|-------------|
| POST | `/storages` | `[]` | `CreateStorageLinkDto`: `name` (string), `path?` (string), `size` (number), `contentType` (EFileType enum) | `CreateStorageLinkResponse` | Issue a pre-signed S3 upload link under `users/<userId>/<path>/`. Backend chosen by `STORAGE_SERVICE` env via `StorageCreator`. |


---

# Inbound

# Inbound Domain — API Contract (NestJS → Go migration reference)

WMS service: `apps/wms-service`. All responses are wrapped in `IResponse<T>` (envelope with the typed payload). List endpoints return `PaginateResponse<T>` (`data[]` + page/limit/total). DTOs that extend `ListDto`/`PaginateRequest` carry pagination: `skip`, `limit`, `selects?[]`, `searchText?`, `sort?`.

Auth/tenancy: `@PartnerAuth('...')` and `@MobileAuth('...')` resolve the authenticated partner/user and bind the tenant connection (multi-tenant). `@Public(...)` = no auth. `@Permissions([EWMSPermissionCode.X])` enforces RBAC; an empty `@Permissions([])` means authenticated-but-no-specific-permission. `@ReCAPTCHAv3()` adds CAPTCHA validation on public endpoints.

---

### Inbound Order — Web API  (base path `/inbound-orders`)
Auth: `@PartnerAuth('WEB Inbound Order')`.

| Method | Path | Permission | Request (DTO key fields) | Response | Description |
|--------|------|-----------|--------------------------|----------|-------------|
| POST | `/inbound-orders/list` | INBOUNDORDER_ACCESS | `ListInboundDto`: `filter?{statuses[], arrivalDate(DateDto), createdAt(DateDto), customerIds[], sources[], allowCreateReceipt?}` + pagination | `PaginateResponse<InboundOrderAggregate>` | Paginated list with filter/search |
| POST | `/inbound-orders/export` | INBOUNDORDER_EXPORT | `ListInboundDto` (same) | `any[][]` | Export rows (spreadsheet) |
| POST | `/inbound-orders/count` | INBOUNDORDER_ACCESS | — | `{ [status]: number }` | Counts grouped by wmsStatus |
| POST | `/inbound-orders/filtering-options` | INBOUNDORDER_ACCESS | — | `InboundFilterOption` | Available filter options |
| GET | `/inbound-orders/:id` | INBOUNDORDER_ACCESS | path `id` | `InboundOrder` | Get one |
| GET | `/inbound-orders/:id/detail` | INBOUNDORDER_ACCESS | path `id` | `InboundOrder` | Detail (alias of get one) |
| GET | `/inbound-orders/:id/activities` | INBOUNDORDER_ACCESS | path `id` | `InboundOrderActivity[]` | Activity log |
| GET | `/inbound-orders/:id/tracking` | INBOUNDORDER_ACCESS | path `id` | `Activity[]` | Tracking timeline |
| POST | `/inbound-orders/:id/accept` | INBOUNDORDER_UPDATE | path `id` | `InboundOrder` | → wmsStatus ACCEPTED, allowCreateReceiptNote=true |
| POST | `/inbound-orders/:id/cancel` | INBOUNDORDER_UPDATE | path `id` | `InboundOrder` | → CANCELLED, allowCreateReceiptNote=false |
| POST | `/inbound-orders/:id/complete` | INBOUNDORDER_UPDATE | `QuantityControlDto`: `qcStatus(EQualityControl)` | `InboundOrder` | → RECEIVED + records qcStatus |

### Inbound Order — Mobile API  (base path `/mobile/inbound-orders`)
Auth: `@PartnerAuth('MOBILE Inbound Order')`.

| Method | Path | Permission | Request (DTO key fields) | Response | Description |
|--------|------|-----------|--------------------------|----------|-------------|
| POST | `/mobile/inbound-orders/list` | INBOUNDORDER_ACCESS | `ListInboundDto`; forces `filter.allowCreateReceipt=true`, `selects=['no','general','wmsStatus']` | `PaginateResponse<InboundMobile>` | Reduced-field list (receipt-eligible) |
| POST | `/mobile/inbound-orders/list-for-receipt` | INBOUNDORDER_ACCESS | `ListInboundDto` | `PaginateResponse<InboundMobile>` | Orders eligible for receipt creation |
| POST | `/mobile/inbound-orders/count` | INBOUNDORDER_ACCESS | — | `{ [status]: number }` | Counts by status |
| POST | `/mobile/inbound-orders/filtering-options` | INBOUNDORDER_ACCESS | — | `InboundFilterOption` | Filter options |
| GET | `/mobile/inbound-orders/:id` | INBOUNDORDER_ACCESS | path `id` | `InboundOrder` | Get one |
| GET | `/mobile/inbound-orders/:id/detail` | INBOUNDORDER_ACCESS | path `id` | `InboundOrder` | Detail |
| POST | `/mobile/inbound-orders/:id/accept` | INBOUNDORDER_UPDATE | path `id` | `InboundOrder` | → ACCEPTED |
| POST | `/mobile/inbound-orders/:id/cancel` | INBOUNDORDER_UPDATE | path `id` | `InboundOrder` | → CANCELLED |
| POST | `/mobile/inbound-orders/:id/complete` | INBOUNDORDER_UPDATE | path `id` (no body) | `InboundOrder` | → RECEIVED (no qcStatus param, unlike web) |

---

### Receipt Note — Web API  (base path `/receipt-notes`)
Auth: `@PartnerAuth('WEB Receipt Note')`.

| Method | Path | Permission | Request (DTO key fields) | Response | Description |
|--------|------|-----------|--------------------------|----------|-------------|
| POST | `/receipt-notes` | RECEIPT_CREATE | `DraftReceiptNIssueRequestDto`: `receipt(DraftReceiptNoteDto: lotNo?, inboundOrder, items[], inboundLocation, general, putAwayAutoCreate?, customFieldMapping?)`, `issues?(ReceiptIssueDto[])` | `ReceiptNote` | Create draft receipt + optional issues |
| POST | `/receipt-notes/complete` | RECEIPT_CREATE | `CreateReceiptNIssueRequestDto`: `receipt(ReceiptNoteDto)`, `issues?(ReceiptIssueDto[])` | `ReceiptNote` | Create and immediately complete |
| PUT | `/receipt-notes/:id` | RECEIPT_UPDATE | `UpdateReceiptNoteDto` (ReceiptNoteDto, fields optional) | `ReceiptNote` | Update |
| POST | `/receipt-notes/:id/complete` | RECEIPT_UPDATE | `ReceiptNoteDto` | `ReceiptNote` | Complete an in-progress receipt |
| POST | `/receipt-notes/all` | RECEIPT_ACCESS | `ListAllReceiptDto`: `filter?(ListAllReceiptFilterDto: status, orderId, assigneeId, createdBy, locked, locationId, createdAt)` | `ReceiptNote[]` | All receipts for inbound orders |
| GET | `/receipt-notes/:id` | RECEIPT_ACCESS | path `id` | `ReceiptNote` | Get one |
| GET | `/receipt-notes/:id/detail` | RECEIPT_ACCESS | path `id` | `ReceiptNoteDetail` | Detail with customer info |
| POST | `/receipt-notes/calc-remain` | RECEIPT_ACCESS | `ListAllReceiptFilterDto` | `ReceiptNoteItem[]` | Remaining qty across receipts |
| GET | `/receipt-notes/:id/activities` | RECEIPT_ACCESS | path `id` | `ReceiptNoteActivity[]` | Activity history |
| POST | `/receipt-notes/import` | RECEIPT_ACCESS | `ListReceiptNoteImportDto`: `receiptNotes(ReceiptNoteImportDto[]: index, inboundOrderNo, actualArrivalTime, assigneeNo, remark)` | `ReceiptNote[]` | Bulk import |
| POST | `/receipt-notes/export` | RECEIPT_ACCESS, RECEIPT_EXPORT | `ListReceiptDto`: `filter?(ReceiptFilterDto: statuses[], assigneeIds[], createdAt, updatedAt, isAllowCreatePutAway, customerIds[])` | `any[][]` | Export |
| POST | `/receipt-notes/filtering-options` | RECEIPT_ACCESS | — | `ReceiptFilterOption` | Filter options |
| DELETE | `/receipt-notes/:id` | RECEIPT_UPDATE | path `id` | `boolean` | Delete |

### Receipt Note — Mobile API  (base path `/mobile/receipt-notes`)
Auth: `@PartnerAuth('MOBILE Receipt Note')`.

| Method | Path | Permission | Request (DTO key fields) | Response | Description |
|--------|------|-----------|--------------------------|----------|-------------|
| POST | `/mobile/receipt-notes` | RECEIPT_CREATE | `DraftReceiptNIssueRequestDto`: `receipt(DraftReceiptNoteDto)`, `issues?[]` | `ReceiptNote` | Create draft |
| POST | `/mobile/receipt-notes/create-from-order` | RECEIPT_CREATE | `CreateReceiptFromOrderRequestDto`: `orderId` | `ReceiptNote` | Auto-create from order |
| PUT | `/mobile/receipt-notes/:id` | RECEIPT_UPDATE | `DraftReceiptNoteDto` | `ReceiptNote` | Update |
| PUT | `/mobile/receipt-notes/:id/item` | RECEIPT_UPDATE | `UpdateReceiptItemRequestDto`: `itemId`, `qty?`, `batchNo?` | `ReceiptNoteItem` | Update one item |
| POST | `/mobile/receipt-notes/complete` | RECEIPT_CREATE | `CreateReceiptNIssueRequestDto` | `ReceiptNote` | Create + complete |
| POST | `/mobile/receipt-notes/:id/complete` | RECEIPT_UPDATE | `CompleteReceiptRequestDto`: `locationId?`, `qcStatus(EQualityControl)` | `ReceiptNote` | Complete with QC status |
| POST | `/mobile/receipt-notes/all` | RECEIPT_ACCESS | `ListAllReceiptDto` (auto-filtered by current user as assignee) | `ReceiptNoteDetail[]` | All (own) receipts |
| POST | `/mobile/receipt-notes/calc-remain` | RECEIPT_ACCESS | `ListAllReceiptFilterDto` | `ReceiptNoteItem[]` | Remaining qty |
| POST | `/mobile/receipt-notes/list` | RECEIPT_ACCESS | `ListReceiptDto`: `filter?(ReceiptFilterDto)` | `PaginateResponse<ReceiptNote>` | Paginated list |
| GET | `/mobile/receipt-notes/:id` | RECEIPT_ACCESS | path `id` | `ReceiptNote` | Get one |
| GET | `/mobile/receipt-notes/:id/detail` | RECEIPT_ACCESS | path `id` | `ReceiptNoteDetail` | Detail |
| POST | `/mobile/receipt-notes/count` | RECEIPT_ACCESS | — | `{ [status]: number }` | Counts by status |
| DELETE | `/mobile/receipt-notes/:id` | RECEIPT_UPDATE | path `id` | `boolean` | Delete |

---

### Receipt Issue — Web API  (base path `/receipt-issues`)
Auth: `@PartnerAuth('WEB Receipt Issue')`. Note: all handlers use `@Permissions([])` (authenticated, no specific permission).

| Method | Path | Permission | Request (DTO key fields) | Response | Description |
|--------|------|-----------|--------------------------|----------|-------------|
| POST | `/receipt-issues` | (none) | `ReceiptIssueDto`: `receipt?(RefEntity)`, `item(RefEntity)`, `order(RefEntity)`, `sku`, `quantity(min1)`, `note?(max200)`, `attachments?(max5)` | `ReceiptIssue` | Create issue |
| PUT | `/receipt-issues/:id` | (none) | `UpdateReceiptIssueDto` (extends ReceiptIssueDto; `item`+`sku` immutable/skipped) | `ReceiptIssue` | Update |
| GET | `/receipt-issues/:id` | (none) | path `id` | `ReceiptIssue` | Get one |
| POST | `/receipt-issues/all` | (none) | `ListAllReceiptIssuesRequestDto`: `filter?{receiptNoteId?, orderId?}` + pagination | `ReceiptIssue[]` | List all (filter+paginate) |
| POST | `/receipt-issues/get` | (none) | `ReceiptIssueFilterDto`: `receiptId?`, `itemId`(req), `orderId?` | `ReceiptIssue[]` | Get issues by receipt/item/order |

### Receipt Issue — Mobile API  (base path `/mobile/receipt-issues`)
Auth: `@PartnerAuth('MOBILE Receipt Issue')`. All `@Permissions([])`. Endpoints mirror web 1:1.

| Method | Path | Permission | Request (DTO key fields) | Response | Description |
|--------|------|-----------|--------------------------|----------|-------------|
| POST | `/mobile/receipt-issues` | (none) | `ReceiptIssueDto` | `ReceiptIssue` | Create |
| PUT | `/mobile/receipt-issues/:id` | (none) | `UpdateReceiptIssueDto` | `ReceiptIssue` | Update |
| GET | `/mobile/receipt-issues/:id` | (none) | path `id` | `ReceiptIssue` | Get one |
| POST | `/mobile/receipt-issues/all` | (none) | `ListAllReceiptIssuesRequestDto` | `ReceiptIssue[]` | List all |
| POST | `/mobile/receipt-issues/get` | (none) | `ReceiptIssueFilterDto` | `ReceiptIssue[]` | Get by receipt/item/order |

---

### Put Away — Web API  (base path `/putaway-notes`)
Auth: `@PartnerAuth('WEB Put Away Note')`.

| Method | Path | Permission | Request (DTO key fields) | Response | Description |
|--------|------|-----------|--------------------------|----------|-------------|
| POST | `/putaway-notes` | PUTAWAY_ACCESS | `CreatePutAwayRequestDto`: `putAway(PutAwayDto: general{assignee}, inboundLocation?)`, `receiptIds[](min1)` | `PutAwayNote` | Create from receipts |
| POST | `/putaway-notes/list` | PUTAWAY_ACCESS | `ListPutAwayDto`: `filter(PutAwayFilterDto: statuses[], assigneeIds[], createdAt, updatedAt, customerIds[])` + pagination | `PaginateResponse<PutAwayDetail>` | Paginated list |
| GET | `/putaway-notes/:id` | PUTAWAY_ACCESS | path `id` | `PutAwayNote` | Get one |
| PUT | `/putaway-notes/:id` | PUTAWAY_UPDATE | `UpdatePutAwayDto`: `general(PutAwayNoteGeneralDto)`, `inboundLocation` (status must be NEW) | `PutAwayNote` | Update header |
| PUT | `/putaway-notes/:id/items` | PUTAWAY_UPDATE | `UpdatePutAwayItemRequestDto`: `itemId`, `locations(PutAwayItemLocation[] {_id,no,quantity}, min1)` | `PutAwayNote` | Set item locations |
| PUT | `/putaway-notes/:id/remove-location` | PUTAWAY_UPDATE | `RemovePutAwayLocationRequestDto`: `itemId`, `locationId` | `PutAwayNote` | Remove actual location |
| PUT | `/putaway-notes/:id/remove-planning` | PUTAWAY_UPDATE | `RemovePutAwayLocationRequestDto`: `itemId`, `locationId` | `PutAwayNote` | Remove planning location |
| POST | `/putaway-notes/:id/start` | PUTAWAY_UPDATE | `PutAwayNoteGeneralDto`: `assignee(RefEntity)` | `PutAwayNote` | NEW→IN_PROGRESS, set startDate |
| POST | `/putaway-notes/:id/complete` | PUTAWAY_UPDATE | path `id` | `PutAwayNote` | → COMPLETED |
| POST | `/putaway-notes/:id/send` | (none) | path `id` | `PutAwayNote` | Send put-away note |
| POST | `/putaway-notes/count` | PUTAWAY_ACCESS | — | `{ [status]: number }` | Counts by status |
| GET | `/putaway-notes/:id/activities` | PUTAWAY_ACCESS | path `id` | `PutAwayActivity[]` | Activity history |
| POST | `/putaway-notes/filtering-options` | PUTAWAY_ACCESS | — | `PutAwayFilterOption` (customers[]) | Filter options |
| POST | `/putaway-notes/export` | PUTAWAY_EXPORT | `ListPutAwayDto` | `any[][]` | Export |

### Put Away — Mobile API  (base path `/mobile/putaway-notes`)
Auth: `@PartnerAuth('MOBILE Put Away Note')`. Several read handlers have no permission decorator.

| Method | Path | Permission | Request (DTO key fields) | Response | Description |
|--------|------|-----------|--------------------------|----------|-------------|
| GET | `/mobile/putaway-notes/:id` | (none) | path `id` | `PutAwayNote` | Get one (current-user context) |
| GET | `/mobile/putaway-notes/:id/calc-remain/:itemId` | (none) | path `id`, `itemId` | `PutAwayItem` | Remaining qty for item |
| GET | `/mobile/putaway-notes/:id/processed` | (none) | path `id` | `PutAwayProcessedMobileResponse` {total, processed, locations} | Processed vs total |
| GET | `/mobile/putaway-notes/:id/items/:locationId` | (none) | path `id`, `locationId` | `PutAwayItemMobile[]` | Items at actual location |
| GET | `/mobile/putaway-notes/:id/items-planning/:locationId` | (none) | path `id`, `locationId` | `PutAwayItemMobile[]` | Items at planning location |
| PUT | `/mobile/putaway-notes/:id/items` | PUTAWAY_UPDATE | `UpdatePutAwayItemMobileRequestDto`: `locationId`, `locationNo`, `items(ItemMobileQuantity[] {_id,no,quantity}, min1)` | `PutAwayNote` | Update qty after scan |
| PUT | `/mobile/putaway-notes/:id/remove-item` | PUTAWAY_UPDATE | `RemovePutAwayLocationRequestDto`: `itemId`, `locationId` | `PutAwayNote` | Remove item from location |
| POST | `/mobile/putaway-notes/:id/start` | PUTAWAY_UPDATE | path `id` | `PutAwayNote` | IN_PROGRESS, startDate, assignee=current user, isDispatch=true |
| POST | `/mobile/putaway-notes/:id/complete` | PUTAWAY_UPDATE | path `id` | `PutAwayNote` | → COMPLETED |
| POST | `/mobile/putaway-notes/all` | PUTAWAY_ACCESS | `ListPutAwayDto` (filter merged with assigneeIds=[current user]) | `PutAwayNote[]` | All own put-aways |
| POST | `/mobile/putaway-notes/count` | PUTAWAY_ACCESS | — | `{ [status]: number }` | Counts by status |

---

### Checking — Web API  (base path `/checkings`)
Auth: `@PartnerAuth('WEB Checking')`. No per-handler permission decorators (PartnerAuth only).

| Method | Path | Permission | Request (DTO key fields) | Response | Description |
|--------|------|-----------|--------------------------|----------|-------------|
| POST | `/checkings/list` | (PartnerAuth) | `ListCheckingsReqDto`: `filter?{status?, registeredAt?}` + pagination | `PaginateResponse<Checking>` | Paginated list |
| GET | `/checkings/:id` | (PartnerAuth) | path `id` | `Checking` | Get one |
| PUT | `/checkings/:id/checked-in` | (PartnerAuth) | `CheckInCheckingReqDto`: `dock?` | `Checking` | → CHECKED_IN, assign dock |
| PUT | `/checkings/:id/checked-out` | (PartnerAuth) | `CheckOutCheckingReqDto`: `issueCase?` | `Checking` | → CHECKED_OUT, record issue |
| GET | `/checkings/counting` | (PartnerAuth) | — | `{ [status]: number }` | Counts by status |

### Checking — Mobile API  (base path `/mobile/checkings`)
Auth: `@MobileAuth('MOBILE Checking')`.

| Method | Path | Permission | Request (DTO key fields) | Response | Description |
|--------|------|-----------|--------------------------|----------|-------------|
| POST | `/mobile/checkings/:id/registration` | CHECKING_REGISTRATION_UPDATE | path `id` | `Checking` | Register (DRAFT→NEW) |
| GET | `/mobile/checkings/:id` | CHECKING_ACCESS | path `id` | `Checking` | Get one |
| PUT | `/mobile/checkings/:id/checked-in` | CHECKING_CHECK_IN_UPDATE | `CheckInCheckingMobileReqDto`: `dock?` | `Checking` | → CHECKED_IN |
| PUT | `/mobile/checkings/:id/checked-out` | CHECKING_CHECK_OUT_UPDATE | `CheckOutCheckingMobileReqDto`: `issueCase?` | `Checking` | → CHECKED_OUT |
| PUT | `/mobile/checkings/:id/closed` | CHECKING_CLOSING_UPDATE | `CloseCheckingMobileReqDto`: `securityAttachment?(Attachment[])` | `Checking` | → CLOSED |
| POST | `/mobile/checkings/list` | CHECKING_ACCESS | `ListCheckingsMobileReqDto`: `filter?{status?, registeredAt?}` + pagination | `PaginateResponse<Checking>` | Paginated list |
| GET | `/mobile/checkings/counting` | CHECKING_ACCESS | — | `{ [status]: number }` | Counts by status |

### Checking — Public API  (base path `/public/checkings`)
Auth: `@Public('WEB PUBLIC Checking')` — NO authentication. Tenant resolved/validated via IAM broker (`PROJECT_CHECK_EXIST`).

| Method | Path | Permission | Request (DTO key fields) | Response | Description |
|--------|------|-----------|--------------------------|----------|-------------|
| POST | `/public/checkings` | none + `@ReCAPTCHAv3()` | `CreateCheckingReqDto`: `tenantId`(req), `driverName`, `driverPhone`, `licensePlate`, `purpose(INBOUND/OUTBOUND)`, `orderCode?`, `driverAttachment?[]` (status/dock/securityAttachment/issueCase/registeredAt skipped) | `Checking` (status=DRAFT) | Public create checking |
| GET | `/public/checkings/:id` | none | path `id`, query `tenantId`(req) | `Checking` (DRAFT only) | Retrieve own DRAFT checking; 404 if not DRAFT/wrong tenant |


---

# Outbound

# Outbound Domain — HTTP API (migration reference)

Source: `apps/wms-service/src/libs/modules/{outbound.order,batch.order,picklist,packing,delivery.note}/{controller,*.mobile.controller}.ts` + `dto/*`.

## Auth & common conventions

- **`@PartnerAuth(tag)`** (on every controller below) = `PartnerAuthGuard` + `ThrottlerBehindProxyGuard`. Requires headers: `Authorization` (bearer), `X-TENANT-ID` (company number — drives tenant scoping), `locale` (default `vi`), `timezone` (default `+07`). All endpoints are tenant-scoped via `X-TENANT-ID`.
- **`@Permissions([...])`** enforces WMS permission codes (`EWMSPermissionCode` from `iam-models/lib/permission`) via guard. An empty `@Permissions([])` = authenticated only, no specific permission required. Permission column below shows the code(s); `—` = authenticated only.
- **Response envelope:** every handler returns `IResponse<T>` = `{ code, message, data: T }` via `resOk(ERROR_CODE.*[locale], data)`. The "Response" column gives the `data` type `T`.
- **List request base `ListDto`** (extended by all `list`/`all` filter DTOs): `sort? {sortBy string, sortType ASC|DESC}`, `paging? {currentPage? number, pageSize? number}`, `search? string`, `selects? string[]`, `join? string[]`, plus a module-specific `filter?` object. `DateDto` = `{from Date, to Date}`. `PaginateResponse<T>` = paginated list wrapper.
- Param `:id` is the document `_id` (UUID string).

---

### Outbound Order — Web API (base path `/outbound-orders`)
Auth: PartnerAuth ("WEB Outbound Order").

| Method | Path | Permission | Request (key fields) | Response | Description |
|--------|------|-----------|----------------------|----------|-------------|
| POST | `/export` | OUTBOUNDORDER_EXPORT | `ListOutboundDto` (see /list) | `any[][]` | Export filtered orders as tabular rows. |
| POST | `/list` | OUTBOUNDORDER_ACCESS | `ListOutboundDto`: ListDto + `filter?{statuses? E_WMSStatusOutbound[], expectedDeliveryDate? DateDto, createdAt? DateDto, customerIds? string[], sources? EOrderSource[], warehouseLocationId? string, type? EOrderType, allowCreatePicklist? boolean, eta? DateDto, customerId? string, shippingCarrier?{transportationType EOrderTransportationType, thirdPartyLogistic? EThirdPartyLogistic, wareflexTransportation?{no,companyName}}, batchOrderId? string}` | `PaginateResponse<OutboundOrderAggregate>` | Paginated list with filters. |
| GET | `/:id` | OUTBOUNDORDER_ACCESS | path `id` | `OutboundOrder` | Get one order. |
| POST | `/count` | — | `CountingOutboundOrderByStatusRequestDto{type? EOrderType}` | `{[status]: number}` | Count orders grouped by status. |
| GET | `/:id/activities` | OUTBOUNDORDER_ACCESS | path `id` | `OutboundOrderActivity[]` | Activity log. |
| POST | `/filtering-options` | OUTBOUNDORDER_ACCESS | — | `OutboundFilterOption` | Available filter option values. |
| POST | `/:id/accept` | OUTBOUNDORDER_UPDATE | path `id` | `OutboundOrder` | Accept order (status → ACCEPTED). |
| POST | `/:id/cancel` | OUTBOUNDORDER_UPDATE | path `id` | `OutboundOrder` | Cancel order. |
| POST | `/all` | — | `ListAllOutboundRequestDto`: ListDto + `filter{orderNos string[], status? E_WMSStatusOutbound}` | `OutboundOrder[]` | Non-paginated fetch by order numbers/status. |
| GET | `/shipping-carriers` | — | — | `ShippingCarrierFilter[]` | Distinct shipping carriers (for filters). |
| GET | `/:id/tracking` | OUTBOUNDORDER_ACCESS | path `id` | `Activity[]` | Tracking timeline. |
| POST | `/` | — | `CreateOrderFromBatchOrderReqDto{batchOrderId string, items[{_id string, quantity number≥1}], transportation?{name?,phone?,licensePlate?}, attachments?[Attachment] (max 5)}` | created order(s) | Create an outbound order from a batch order. |

> Note: `OutboundOrderDto`/`OutboundOrderDraftDto` (in `dto/base.ts`,`dto/draft.ts`) are full create/draft payload shapes (general/items/totals/warehouse) — present in the module but not wired to a handler in this web controller (used by command/import pipelines).

### Outbound Order — Mobile API (base path `/mobile/outbound-orders`)
Auth: PartnerAuth ("MOBILE Outbound Order").

| Method | Path | Permission | Request | Response | Description |
|--------|------|-----------|---------|----------|-------------|
| GET | `/:id` | OUTBOUNDORDER_ACCESS | path `id` | `OutboundOrder` | Get one order (mobile). |

---

### Batch Order — Web API (base path `/batch-orders`)
Auth: PartnerAuth ("WEB Batch Order"). All handlers authenticated only (no `@Permissions`).

| Method | Path | Permission | Request (key fields) | Response | Description |
|--------|------|-----------|----------------------|----------|-------------|
| POST | `/list` | — | `ListBatchOrdersReqDto`: ListDto + `filter?{status? EBatchOrderStatus, customerId? string}` | `PaginateResponse<BatchOrder>` | Paginated batch orders. |
| GET | `/:id` | — | path `id` | `BatchOrder` | Get one (404 NotFound if missing). |
| GET | `/count` | — | — | `{[status]: number}` | Count batch orders by status. |
| POST | `/:id/accept` | — | path `id` | `BatchOrder` | Accept batch order. |
| GET | `/:id/orders` | — | path `id` | `OutboundOrder[]` | Outbound orders derived from this batch (match `batchOrder._id`, sort createdAt desc). |

---

### Pick List — Web API (base path `/picklists`)
Auth: PartnerAuth ("WEB Pick List").

| Method | Path | Permission | Request (key fields) | Response | Description |
|--------|------|-----------|----------------------|----------|-------------|
| POST | `/` | PICK_CREATE | `PickListDto`: `assignee RefEntity, totalCount? OrderTotalCount[], startDate?, endDate?, packingLocation? RefEntity, customFieldMapping?, outboundOrders[≥1]{_id, no, items[PicklistItem]{_id,no,name?,sku,uom?,locations?[{_id,quantity≥0,expiryDate?,inventoryId,pickedQuantity?,locationId,locationNo}],outboundMethod?,expiryDate?,serial?,batchNo?,packageHU?,productionDate?,shelfLife?,productDimension?,measure?,barcode?,itemCount}}` | `Picklist` | Create a picklist. |
| POST | `/list` | PICK_ACCESS | `ListPicklistDto`: ListDto + `filter?{statuses? EPicklistStatus[], assigneeIds? string[], createdAt? DateDto, updatedAt? DateDto}` | `PaginateResponse<Picklist>` | Paginated list. |
| POST | `/all` | PICK_ACCESS | `ListAllPicklistDto`: ListDto + `filter?{status? EPicklistStatus, orderId? string}` | `Picklist[]` | Non-paginated (e.g. for an outbound order). |
| GET | `/:id` | PICK_ACCESS | path `id` | `Picklist` | Get by id. |
| GET | `/:id/detail` | — | path `id` | `Picklist` | Detail (mediator query w/ joins). |
| POST | `/:id/start` | — | path `id` | `Picklist` | Start (requires status=NEW, else ValidationError; → IN_PROGRESS, sets startDate). |
| POST | `/:id/complete` | — | path `id` | `Picklist` | Complete picklist. |
| POST | `/:id/send` | — | path `id` | `Picklist` | Send picklist. |
| POST | `/:id/outbound-picked/:outboundId` | — | path `id`,`outboundId` | `Picklist` | Mark a contained outbound order as picked. |
| PUT | `/:id` | PICK_UPDATE | `PickListUpdateDto` (PickListDto with optional `assignee`; `outboundOrders` skipped on this path) | `Picklist` | Update picklist. |
| PUT | `/:id/update-locations` | — | `UpdatePicklistLocationDto{orderId string, itemId string, locations?[PicklistItemLocation]}` | `Picklist` | Update pick locations of an item. |
| GET | `/:id/activities` | PICK_ACCESS | path `id` | `PicklistActivity[]` | Activity log. |
| POST | `/export` | — | `ListPicklistDto` | `any[][]` | Export. |
| POST | `/import` | PICK_CREATE | `PicklistImportsDto{picklist[{index 2..202, group int>0, outboundOrderNo string, assigneeNo string, remark?}]}` | `Picklist[]` | Bulk import picklists from rows. |
| POST | `/count` | — | — | `{[status]: number}` | Count by status. |
| PUT | `/:id/assignees` | — | `UpdateAssigneeReqDto` (RefEntity: `{_id,no,name?,phone?}`) | `Picklist` | Reassign picker. |

### Pick List — Mobile API (base path `/mobile/picklists`)
Auth: PartnerAuth ("MOBILE Pick List").

| Method | Path | Permission | Request (key fields) | Response | Description |
|--------|------|-----------|----------------------|----------|-------------|
| POST | `/list` | PICK_ACCESS | `ListPicklistDto` (same as web) | `PaginateResponse<Picklist>` | Mobile paginated list. |
| POST | `/all` | PICK_ACCESS | `ListPicklistDto` | `Picklist[]` | Mobile non-paginated. |
| GET | `/:id` | PICK_ACCESS | path `id` | `Picklist` | Get by id. |
| POST | `/:id/list-items/` | — | `PicklistMobileReqDto{pickLocationNo string, itemBarcode? string}` (other fields skipped) | `any` (location items) | Items at a pick location. |
| PUT | `/:id/pick-item/` | — | `PickedQTYMobileReqDto{pickLocationNo string, itemBarcode string, unitLoadNo?, unitLoadId?, orderNo string, qty? number≥0}` | `Picklist` | Record picked quantity. |
| POST | `/count` | — | — | `{[status]: number}` | Count by status (mobile). |
| GET | `/:id/detail` | — | path `id` | `PicklistDetailMobile` | Mobile detail view. |
| POST | `/recommend-pickup` | — | `InventoryRecommendRequestMobileDto{item{no string, packageHUId string, quantity number, locationNo? string, period? DateDto}}` | `InvRecommendPickupResponse[]` | Recommended pickup locations for an item. |
| POST | `/:id/start` | — | path `id` | `Picklist` | Start (requires status=NEW AND assignee=current user; → IN_PROGRESS, sets startDate). |
| GET | `/:id/unit-load` | — | path `id` | `PicklistUnitLoadRes[]` | Unit loads for the picklist. |

---

### Packing — Web API (base path `/packings`)
Auth: PartnerAuth ("WEB Packing").

| Method | Path | Permission | Request (key fields) | Response | Description |
|--------|------|-----------|----------------------|----------|-------------|
| POST | `/` | PACK_CREATE | `PackingCreatingRequestDto{outboundOrderIds string[]}` | `Packing[]` | Create packing task(s) from outbound orders. |
| POST | `/list` | PACK_ACCESS | `ListPackingRequestDto`: ListDto + `filter?{eta? DateDto, assigneeId? string, status? EPackingStatus, type? EOrderType, priority? EOrderPriority}` | `PaginateResponse<Packing>` | Paginated list. |
| PUT | `/:id/status/in-progress` | PACK_UPDATE | path `id` | updated packing | Move to IN_PROGRESS. |
| PUT | `/:id/completed` | PACK_UPDATE | `PackingCompletedRequestDto{items[{_id string, quantity number≥0}], video? Attachment, outboundLocation{_id,no}, orderCode? string}` | updated packing | Complete packing (records actual quantities, media, outbound location). |
| GET | `/:id` | PACK_ACCESS | path `id` | `Packing` | Get by id (detail). |
| POST | `/counting` | PACK_ACCESS | `CountingPackingByStatusRequestDto{type? EOrderType}` | `{[status]: number}` | Count by status. |

---

### Delivery Note — Web API (base path `/delivery-notes`)
Auth: PartnerAuth ("WEB Delivery Note").

| Method | Path | Permission | Request (key fields) | Response | Description |
|--------|------|-----------|----------------------|----------|-------------|
| POST | `/` | DELIVERY_CREATE | `CreateDeliveryNoteReqDto{outboundOrderIds string[] (≥1)}` | `DeliveryNote` | Create delivery note from outbound orders. |
| POST | `/export` | DELIVERY_ACCESS | `ListDeliveryDto` (see /list) | `any[][]` | Export. |
| POST | `/list` | DELIVERY_ACCESS | `ListDeliveryDto`: ListDto + `filter?{customerId? string, createdAt? DateDto, picklistId? string, status? EDeliveryNoteStatus}` | `PaginateResponse<DeliveryNote>` | Paginated list. |
| GET | `/:id` | DELIVERY_ACCESS | path `id` | `DeliveryNote` | Get by id. |
| GET | `/:id/detail` | DELIVERY_ACCESS | path `id` | `DeliveryNote` | Detail (mediator query). |
| PUT | `/:id` | DELIVERY_UPDATE | `DeliveryNoteUpdateDto{attachments?[Attachment], note? string, deliveryDate? Date}` | `DeliveryNote` | Update delivery note. |
| GET | `/:id/activities` | DELIVERY_ACCESS | path `id` | `DeliveryNoteActivity[]` | Activity log. |
| POST | `/filtering-options` | DELIVERY_ACCESS | — | `DeliveryNoteFilterOption` | Filter option values. |
| PUT | `/:id/confirmation` | DELIVERY_UPDATE | `ConfirmDeliveryNoteReqDto{deliveryDate? Date}` | `DeliveryNote[]` | Confirm delivery (status → DELIVERED). |
| GET | `/counting` | DELIVERY_ACCESS | — | `{[status]: number}` | Count by status. |


---

# Admin / Config / Reports

# Admin / Config / Cross-cutting Domain — HTTP API

WMS service NestJS controllers for the admin/config/cross-cutting modules. Auth guards used:
- `@PartnerAuth('WEB ...')` — tenant (partner) web portal; resolves tenant + user + permissions from token.
- `@MobileAuth('MOBILE ...')` / `@PartnerAuth('MOBILE ...')` — mobile app session.
- `@SuperAdminAuth('SUPER ADMIN ...')` — platform super-admin (cross-tenant).
- Per-route permissions via `@Permissions([EWMSPermissionCode.X])` (empty `[]` = authenticated only, no specific permission).

Common request envelope for list endpoints: `{ search?: string, paging: { currentPage, pageSize }, filter?: {...}, sortBy?, sortType? }`. Response wrapper `IResponse<T>`; paginated as `PaginateResponse<T> = { docs: T[], paging: { currentPage, pageSize, pageTotal, totalSize } }`.

---

### User — Web API (base path `/users`)
Auth: `@PartnerAuth('WEB User')`. (User entity sourced from IAM broker `PROJECT_MEMBER_*`, not WMS Mongo.)

| Method | Path | Permission | Request (key fields) | Response | Description |
|--------|------|-----------|----------------------|----------|-------------|
| POST | `/list` | USER_ACCESS | ListUserDto: search, paging, filter{ status?:EUserStatus, createdAt?:{from,to}, roles?:EUserRoles[] } | PaginateResponse<User> | Paginated users (projected from IAM project members) |
| POST | `/all` | USER_ACCESS | — | User[] | All users (no paging) |
| POST | `/invite` | USER_CREATE | UserDto: firstName, lastName, email?, phone?, jobTitle?, roleId?, avatar?, isMainContact? | any | Invite user via IAM |
| GET | `/:id` | USER_ACCESS | id | User | Get one user |
| PUT | `/:id` | USER_UPDATE | UpdateUserDto: avatar?, jobTitle?, roleId?, warehouseNo?, isMainContact? | User | Update user |
| DELETE | `/:id` | USER_DELETE | id | boolean | Soft-delete user via IAM |

### User — Current ("me") (base path `/user`)
Auth: `@PartnerAuth('WEB User Current')`.

| Method | Path | Permission | Request | Response | Description |
|--------|------|-----------|---------|----------|-------------|
| GET | `/` | (none) | — | User & { permissions: EPermission[] } | Current authenticated user + resolved permissions |

### User — Mobile API (base path `/mobile/users`)
Auth: `@MobileAuth('MOBILE User')`.

| Method | Path | Permission | Request (key fields) | Response | Description |
|--------|------|-----------|----------------------|----------|-------------|
| PUT | `/device` | USER_UPDATE | UserCurrentDeviceDto: oneSignalToken? | UserDevice | Register/update mobile push device |

**Enums:** EUserStatus(ACTIVE, INACTIVE); EUserRoles(ADMINISTRATOR, CLERK, OPERATOR); EUserContractType(FULL_TIME, PART_TIME, CONTRACTOR).

---

### UserSetting — Web API (base path `/user-setting`)
Auth: `@PartnerAuth('WEB User Setting')`. (Backed by `UserSettings` collection.)

| Method | Path | Permission | Request (key fields) | Response | Description |
|--------|------|-----------|----------------------|----------|-------------|
| POST | `/` | SETTINGS_CREATE | CreateOrUpdateUserSettingDto: key (string), data (any) | UserSetting | Upsert a setting under `setting.<key>` for current user |
| GET | `/` | SETTINGS_ACCESS | — | UserSetting | Get current user's settings document |

---

### Role — Web API (base path `/roles`)
Auth: `@PartnerAuth('WEB Role')`. (Roles sourced from IAM broker `PROJECT_ROLE_*`, not WMS Mongo.)

| Method | Path | Permission | Request (key fields) | Response | Description |
|--------|------|-----------|----------------------|----------|-------------|
| POST | `/` | SETTINGS_CREATE | RoleDto: name (≤50), permissions: EPermission[] (≥1), description? (≤500) | Role | Create custom role |
| POST | `/list` | SETTINGS_ACCESS | ListRoleDto: search, paging | PaginateResponse<Role> | List roles |
| GET | `/:id` | SETTINGS_ACCESS | id | Role | Get one role |
| GET | `/:id/users` | SETTINGS_ACCESS | id | User[] | Active users assigned to role |
| PUT | `/:id` | SETTINGS_UPDATE | RoleDto | Role | Update role (system roles immutable) |
| DELETE | `/:id` | SETTINGS_DELETE | id | boolean | Delete role (only if not in use) |

**Enums:** `EPermission` (~94 codes; `WMS_ALL` wildcard + per-module ACCESS/CREATE/UPDATE/DELETE/EXPORT, e.g. USER_*, ITEM_*, ITEMGROUP_*, PARTNER_*, LOCATION_*, INBOUNDORDER_*, RECEIPT_*, PUTAWAY_*, OUTBOUNDORDER_*, PICK_*, DELIVERY_*, PACK_*, STOCKADJUSTMENT_*, STOCKTRANSFER_*, REPORT*_*, DASHBOARD_*, PRINTING_ACCESS, SETTINGS_*).

---

### Company — Super-Admin Web API (base path `/super-admin/companies`)
Auth: `@SuperAdminAuth('SUPER ADMIN Company')`. (Company sourced from IAM `ORGANIZATION_LIST` as OrganizationAggregate, app=WMS; not WMS Mongo.)

| Method | Path | Permission | Request (key fields) | Response | Description |
|--------|------|-----------|----------------------|----------|-------------|
| POST | `/list` | (super-admin) | ListCompanyDto: search, paging | PaginateResponse<Company> | List organizations (companies) with WMS projects |
| GET | `/:id/warehouses` | (super-admin) | companyId | Warehouse[] | Warehouses for a company |

---

### CustomField — Web API (base path `/custom-fields`)
Auth: `@PartnerAuth('WEB Custom Field')`.

| Method | Path | Permission | Request (key fields) | Response | Description |
|--------|------|-----------|----------------------|----------|-------------|
| POST | `/` | (Custom Field) | CustomFieldDto: name, type (ECustomFieldType), extraData? | CustomField | Create field def (`_id`=`type_name`) |
| PUT | `/:id` | | UpdateCustomFieldDto: extraData (type/name immutable) | CustomField | Update field def |
| DELETE | `/:id` | | id | boolean | Delete field (cascades to mappings) |
| GET | `/:id` | | id | CustomField | Get one |
| GET | `/:id/unique` | | id | boolean | Check `_id` uniqueness |
| POST | `/list` | | ListCustomFieldRequestDto: paging, filter{ createdAt?, updatedAt?, type? } | PaginateResponse<CustomField> | Paginated list |
| POST | `/all` | | ListAllCustomFieldRequestDto: filter{ createdAt?, updatedAt? } | CustomField[] | All (no paging) |
| POST | `/all/unmapped` | | GetAllCustomFieldUnmappedDto: entity (EEntity), mappingType (ECustomFieldMappingType) | CustomField[] | Fields not yet mapped to entity (filtered SIGNATURE vs FIELD) |

---

### CustomFieldMapping — Web API (base path `/custom-field-mapping`)
Auth: `@PartnerAuth('WEB Custom Field Mapping')`.

| Method | Path | Permission | Request (key fields) | Response | Description |
|--------|------|-----------|----------------------|----------|-------------|
| POST | `/` | (Custom Field Mapping) | CustomFieldMappingDto: entity, customField (ref id), displayName, displayOnMobile, displayOnWeb, required, isAllowMobileModified, isDisplayOnDocument, type | CustomFieldMapping | Bind field to entity (`_id`=`entity_customFieldId`) |
| PUT | `/:id` | | UpdateCustomFieldMappingDto: displayName/displayOn*/required/isAllowMobileModified/isDisplayOnDocument (entity, customField, type immutable) | CustomFieldMapping | Update binding |
| DELETE | `/:id` | | id | boolean | Delete binding (fixes linked list) |
| GET | `/:id` | | id | CustomFieldMapping | Get one |
| POST | `/all` | | ListAllCustomFieldMappingRequestDto: filter{ entity?, type? } | CustomFieldMapping[] | List mappings (ordered via linked list) |
| POST | `/all/unmapped` | | entity | CustomField[] | Unmapped fields for entity |
| PUT | `/:id/re-sorting` | | ReSortCustomFieldMappingDto: next (id) | CustomFieldMapping | Reorder via `next` pointer |

---

### Metadata — Web API (base path `/metadata`)
Auth: `@PartnerAuth('WEB Metadata')`.

| Method | Path | Permission | Request (key fields) | Response | Description |
|--------|------|-----------|----------------------|----------|-------------|
| POST | `/` | (Metadata) | MetadataDto: vi, en, type (EMetadataType), abr?, priority?, group? | Metadata | Create (via pipeline) |
| POST | `/list` | | ListMetadataDto: paging, filter{ type? } | PaginateResponse<Metadata> | Paginated list |
| POST | `/all` | | ListMetadataDto: filter{ type? } | Metadata[] | All by type |
| GET | `/:id` | | id | Metadata | Get one (+ usage check) |
| PUT | `/:id` | | MetadataDto | Metadata | Update (system rows protected) |
| DELETE | `/:id` | | id | boolean | Delete (blocked if in use) |
| POST | `/re-sync` | | — | boolean | Regenerate default metadata; create INBOUND/DAMAGED zones |

---

### Configuration — Web API (base path `/configurations`)
Auth: `@PartnerAuth('WEB Configuration')`.

| Method | Path | Permission | Request (key fields) | Response | Description |
|--------|------|-----------|----------------------|----------|-------------|
| POST | `/default` | (Configuration) | — | Configuration | Generate default config (all flags false) |
| GET | `/` | | — | Configuration | Get tenant configuration |
| PUT | `/` | | ConfigurationDto: inbound?, outbound?, process? (all sub-fields optional) | Configuration | Update config (enabling autoCompletePutAway creates STORAGE zone) |

---

### Dashboard — Web API (base path `/dashboard`)
Auth: `@PartnerAuth('WEB Dashboard')`. Read-only analytics (no schema; aggregates orders/products/inventory).

| Method | Path | Permission | Request (key fields) | Response | Description |
|--------|------|-----------|----------------------|----------|-------------|
| GET | `/overview` | (Dashboard) | — | DashboardOverviewRes: totalOrder{lastMonth,currentMonth}, totalSKU, totalCustomer | Top-line metrics |
| POST | `/statics` | | DashboardStaticsOrderReqDto: from, to | DashboardStaticsOrderRes[] ({month,year,day,numOfRequest{inbound,outbound}}) | Order counts over date range |
| POST | `/statics-statuses` | | DashboardStaticsStatuesReqDto: entity (EDashboardEntity INBOUND\|ORDER), from, to | DashboardStaticsStatusesRes ({[status]:count}) | Status breakdown |
| GET | `/damaged-products/top-five` | | — | DashboardDamagedProduct[] (item, totalQuantity, location) | Top 5 damaged products |
| GET | `/expired-products/top-five` | | — | DashboardExpiredProduct[] (item, itemExpiredDate, totalQuantity) | Top 5 expired products |

---

### Report — Web API (base path `/reports`)
Auth: `@PartnerAuth` (report permissions per route). All POST list endpoints take `ListDto` (paging/sort) + `filter`. Export endpoints force `pageSize=300`, `sortBy='_id'`, `sortType=ASC`, and most require `filter.transactionDate.to`.

| Method | Path | Permission | Request (filter key fields) | Response | Description |
|--------|------|-----------|----------------------|----------|-------------|
| POST | `/on-hand` | REPORTONHAND_ACCESS | customerId?, itemNo?, packageHuId?, itemReceivedDate?{from,to}, transactionDate?{from,to} | PaginateResponse<ReportInventoryOnHand> | Current on-hand by location/item/customer |
| POST | `/on-hand/export` | REPORTONHAND_EXPORT | (as above, no itemNo/packageHuId) | PaginateResponse<WarehouseLocation> | Export on-hand (pageSize 300) |
| POST | `/summary` | (none) | customerId?, itemNo?, packageHuId?, transactionDate?{from,to}, storageDate?{from?,to?} | PaginateResponse<ReportInventorySummary> | stock/available/pendingIn/pendingOut |
| POST | `/summary/export` | (none) | (as above; requires transactionDate.to) | PaginateResponse<InventoryPeriodResponse> | Export summary |
| POST | `/transaction` | REPORTTRANSACTION_ACCESS | customerId?, itemNo?, transactionDate?{from,to}, transactionType?:EInventoryTransType | PaginateResponse<ReportInventoryTransaction> | Transaction history |
| POST | `/expiry-date` | REPORTEXPIRED_ACCESS | customerId?, itemNo?, packageHuId?, expiryDate?{from,to}, transactionDate?{from,to} | PaginateResponse<ReportInventoryExpiryDate> | Expiry/shelf-life report |
| POST | `/expiry-date/export` | (requires transactionDate.to) | (as above) | PaginateResponse<ReportInventoryExpiryDate> | Export expiry (pageSize 300) |
| POST | `/item-history` | REPORT_ITEM_HISTORY_ACCESS | itemNo (req), transactionDate{from,to} (req) | PaginateResponse<ReportItemHistory> | Per-item movement history |
| POST | `/item-history/export` | REPORT_ITEM_HISTORY_EXPORT | (as above; requires transactionDate.to) | PaginateResponse<ReportItemHistory> | Export item history |
| POST | `/stock-in-out` | REPORTSTOCKINOUT_ACCESS | customerId?, transactionDate?{from,to} | PaginateResponse<ReportStockInOut> | Aggregated in/out movements |
| POST | `/stock-in-out/export` | REPORTSTOCKINOUT_EXPORT | (as above; requires transactionDate.to) | PaginateResponse<ReportStockInOut> | Export stock in/out |

Report responses carry denormalized item (`{_id,name,sku,no,attachment,measure,additionalUOMs[]}`), `customer` (RefPartner), `packageHU` (Metadata), quantities and computed fields (summary: stock, available, pendingIn, pendingOut; expiry: remainingDate, productionDate, itemExpiryDate). Derived in `report/service.ts`; underlying data from `inventory.trans` / `inventory.period` via mediator. (Note `/reports/summary` & `/reports/expiry-date/export` have no explicit permission decorator.)

---

### Aggregation — internal (no HTTP)
Module `apps/.../aggregation/`. Mediator-only `AggregationQuery` ({ productId? } → { product? }); validates product references for other modules. No REST controller, no schema.

---

### Upload — Mobile API (base path `/mobile/upload`)
Auth: `@PartnerAuth('MOBILE Upload')`, Permissions `[]` (authenticated only). Stateless S3 presigned-POST generation; no schema/persistence.

| Method | Path | Permission | Request (key fields) | Response | Description |
|--------|------|-----------|----------------------|----------|-------------|
| POST | `/avatar` | (none) | CreateUploadLinkDto: name, size, contentType (EFileType), path? | CreateUploadLinkResp: url, fields{} | Presigned URL for avatar (`${S3_MOBILE_PATH}/users/{userId}/avatar/`) |
| POST | `/` | (none) | CreateUploadLinkDto | CreateUploadLinkResp | Presigned URL for arbitrary file under user path |

**EFileType:** JPEG(image/jpeg), PNG(image/png), PDF(application/pdf), WORD(.docx MIME), EXCEL(.xlsx MIME). Size validated against `AWS_MAX_SIZE`; presign expires after `AWS_EXPIRES`.
