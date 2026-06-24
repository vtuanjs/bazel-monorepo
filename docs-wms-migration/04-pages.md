# WMS Web Pages Reference

> Source: `apps/wms-web/app/[locale]/...` (Next.js 14 app router) and `apps/wms-web/services/*.service.ts`. Frontend stack (Next.js + AntD 5 + React Query) is already the migration target; this maps each page to the backend endpoints it depends on.

---

# WMS Web — Master-data / Settings / Reporting / Auth pages + API client

Next.js 14 (app router) + AntD 5 + React Query (`@tanstack/react-query`). App dir: `apps/wms-web/app/[locale]`. Route groups: `(private)` (authenticated shell), `(public)` (no auth), and bare top-level routes (`token`, `access-denied`).

---

## Web → API client setup

### httpClient (axios wrapper)
All services call a thin axios wrapper `httpClient<T>(path, config)` from `common-ui/lib/utils/httpClient` (source: `packages/common-ui/utils/httpClient/`). It returns `result.data` (the parsed body), rejecting on error. There are **five flavors**, one per backend, selected by which file you import:

| Import | Base URL env | Used for |
|---|---|---|
| `httpClient` (index.ts) | `TMS_API_URL \|\| OMS_API_URL \|\| WMS_API_URL` + path | **default / WMS** — almost all wms-web services |
| `httpClient/iam` | `IAM_API_URL` + path | auth/identity (`authenticate.service`, `project.service`) |
| `httpClient/platform` | `PLATFORM_API_URL` + path | platform resources |
| `httpClient/common` | `COMMON_API_URL` + path | shared/common resources |
| `httpClient/lead` | (lead svc) | CRM lead resources |

If `path` already contains a scheme (`://` / `^http`) it is used verbatim (so absolute URLs bypass the base). Base URLs come from `process.env.*_API_URL` (Next.js env, injected at build/runtime — these are server-style env vars exposed to the bundle, not `NEXT_PUBLIC_` prefixed in this repo).

### Request interceptor (default client only — `index.ts`)
A single global `axios.interceptors.request.use` runs on the browser (`typeof window !== "undefined"`) and injects headers from `localStorage`:

- `locale` — `"en"` if URL contains `/en`, else `"vi"`.
- `timezone` — from `getTimeZone()`.
- `Authorization` — raw value of `localStorage.token` (the JWT string, **no `Bearer` prefix**), only if present.
- `X-TENANT-ID` — `JSON.parse(localStorage.project).id` (the selected project/tenant id), only if present.

Globals: `axios.defaults.withCredentials = true` and `axios.defaults.headers["Access-Control-Allow-Origin"] = "*"`. There is **no response interceptor** (no central 401 redirect / token refresh — error handling is per-call/per-hook). The IAM/platform/common/lead clients have **no interceptor** and set `Authorization` manually per call where needed (e.g. `getUserInfo` passes `headers: { Authorization: token }`).

Multi-tenant model: tenant = the selected **project** (`X-TENANT-ID = project.id`). There is no separate company/warehouse header in the active code (older `companyNo`/`warehouse` logic is commented out).

### React Query usage
- Single `QueryClient` created at module scope; `QueryClientProvider` wraps the app in `app/[locale]/providers.tsx` (also mounts `ReactQueryDevtools`, AntD `ConfigProvider` with `themeConfig`, `CommonContext` provider holding `userInfo`/`setting`/`metadata`/`breadcrumbs`/modal, and `ToastContainer`).
- No default options set on the client (defaults: stale time 0, retry on, refetch on focus). Pages override per-hook (e.g. `refetchOnWindowFocus: false` on driver-register).
- Pattern: list/detail data via `useQuery` with array query keys (e.g. `["zone-list", filter]`, `["location-list", zoneId, timestamp]`, `["partner-manager"]`); mutations via `useMutation` + `queryClient.invalidateQueries` or a `tableRef.refetch()` / timestamp-bump pattern to refresh tables. Logic lives in colocated `_logic/`/`logic/` hooks (`useXxxManagement`, `useXxxDrawer`, `useCreateRole`, etc).
- Many tables use shared `PostTable` / `PostView` / `MultiLayoutPostTable` wrapper components (from a shared UI lib) that internally drive the list query from a filter/paging object.

### Services index
`services/index.ts` re-exports only a handful as namespaces: `InventoryService`, `LocationService` (default), `DeliveryNoteService`, `UnitLoadService`, `BatchOrderService`. Most pages import service functions directly from the file (`@/services/<x>.service`).

### `services/*.service.ts` → backend resource map

| Service file | Backend base path | Wraps |
|---|---|---|
| `default.service.ts` | `/v1/metadata/all` | bootstrap metadata fetch (POST) |
| `product.service.ts` | `/v1/products` | items/products CRUD + `/list` + `/export` |
| `product.group.service.ts` | `/v1/product-groups` | item groups CRUD + `/list` + `/all` |
| `location.service.ts` (`LocationService`) | `/v1/warehouse-locations` | locations: `/list`, `/all-details`, `/warehouses`, `/warehouse/:id`, `/:id/items`, `/list-recommend`, `/recommend-picklist`, CRUD |
| `zone.service.ts` | `/v1/warehouse-zones` | zones: `/list`, CRUD, `/:id/columns`, `/:id/rows`, `/:id/levels`, `/list-recommend-pick-list`, `/list-recommend-put-away` |
| `unit-load.service.ts` (`UnitLoadService`) | `/v1/unit-loads` | unit loads: `/list`, create, get, delete |
| `user.service.ts` | `/v1/users` | users: `/list`, `/invite`, `/:id`, `/:id/active`, delete |
| `role-permission.service.ts` | `/v1/roles` | roles: `/list`, CRUD, `/:id/users` |
| `setting.service.ts` | `/v1/user-setting`, `/v1/labels` | user settings + label settings CRUD/`/list` |
| `rules.service.ts` | `/v1/configurations` | operation config: GET, PUT, `/default` |
| `custom.field.service.ts` | `/v1/custom-fields` | field definitions: `/list`, CRUD, `/:id/unique`, `/all/unmapped` |
| `custom.field.mapping.service.ts` | `/v1/custom-field-mapping` | field→entity mapping: `/all`, CRUD, `/:id/re-sorting` |
| `metadata.service.ts` | `/v1/metadata` | metadata: `/all`, `/list`, CRUD, `/re-sync` |
| `report.service.ts` | `/v1/reports` | `/on-hand`, `/summary`, `/transaction`, `/expiration`, `/expiry-date`, `/stock-in-out`, `/item-history` (+ `/export` variants) |
| `partner.service.ts` | `/v1/partners` | partners (customers): `/list`, CRUD |
| `point.service.ts` | `/v1/points` | points CRUD + `/list` |
| `inventory.service.ts` (`InventoryService`) | `/v1/inventories` | recommend putaway/pickup/picklist by zone |
| `warehouse.service.ts` | `/v1/warehouses/all` | warehouse list (POST) |
| `taxCodeApi.service.ts` | `https://api.vietqr.io/v2/business/:id` | **external** VietQR tax-code lookup (raw `fetch`) |
| `checking-register.service.ts` | `/v1/public/checkings` | public driver check-in create + detail |
| `authenticate.service.ts` | IAM `/v2/auth/login/token`, `/v2/user`, `/v2/user/change-password` | login token exchange, profile+permissions, change password |
| `project.service.ts` | IAM `/v2/projects/*` | project/tenant list (`getProjects` → `/v2/projects/all`) |
| (others: inbound/outbound/picklist/packing/etc.) | various `/v1/*` | out of scope for this doc |

---

## Data-master

### `/data-master/items` — Items (read-only list)
Purpose: read-only paginated item/product catalog. Key UI: `PostView`/Table, Avatar, Tooltip, metadata category Select filter. Dynamic segments: none.
Calls: product.service → `getProducts` `POST /v1/products/list`. Row "View" → `/data-master/items/{itemId}`.

### `/data-master/items/[itemId]` — Item detail
Purpose: tabbed read-only product detail. Key UI: Tabs (Details, Additional UOM), Spin, SlideView. Dynamic segments: `[itemId]`.
Calls: product.service → `getProduct(itemId)` `GET /v1/products/{itemId}`.

### `/data-master/_items` — Items (CRUD variant)
Purpose: full item list with create modal, delete, export, advanced filters. Key UI: `PostTable`, delete Modal, Avatar, Tooltip; filters Customer (multi), item-group QuerySelect, product-type/method Selects. Dynamic segments: none.
Calls: product.service → `getProducts` `POST /v1/products/list`, `exportProducts` `POST /v1/products/export`, `deleteProduct` `DELETE /v1/products/{id}`; product.group.service → `getProductGroups` `POST /v1/product-groups/list` (filter). Modal: item create/edit.

### `/data-master/_items/[itemId]` — Item detail (inline edit)
Purpose: SlideView edit — left `ItemInformation` form, right `ReportSection`. Key UI: AntD Form, SlideView. Dynamic segments: `[itemId]`.
Calls: product.service → `getProduct(itemId)` `GET /v1/products/{itemId}`, `updateProduct(itemId,data)` `PUT /v1/products/{itemId}`.

### `/data-master/item-groups` — Item groups
Purpose: split-panel product-group management (left list, right detail). Key UI: GroupList (search + pagination + delete), GroupDetail, create/edit Modal (`CreateItemGroupModal`), delete confirm Modal. Dynamic segments: none. Logic: `useCategoriesManagement`.
Calls: product.group.service → `getProductGroups` `POST /v1/product-groups/list`, `deleteProductGroup(id)` `DELETE /v1/product-groups/{id}` (create/edit via modal → `createProductGroup` `POST /v1/product-groups`, `updateProductGroup` `PUT /v1/product-groups/{id}`).

### `/data-master/locations` — Locations (zone-centric view)
Purpose: warehouse zones with Floor/Rack visualization; left zone list with Manual/System radio filter, right `FloorView`/`RackView`. Key UI: Radio.Group, Pagination, Button, `ZoneDrawer`, `ZoneItem`. Dynamic segments: none (zone selected in state).
Calls: zone.service → `getZones`/`getZonies` `POST /v1/warehouse-zones/list`, `deleteZone(id)` `DELETE /v1/warehouse-zones/{id}`; drawer create/edit → `createZone` `POST /v1/warehouse-zones`, `editZone` `PUT /v1/warehouse-zones/{id}`.

### `/data-master/unit-loads` — Unit loads
Purpose: list/manage unit loads with create + detail drawers. Key UI: `PostTable` (Loaded/Empty status Tag, item count), `CreateUnitLoadDrawer`, `DetailUnitLoadDrawer` (+ `PrintUnitLoadCodeModal`), delete `Modal.confirm`. Dynamic segments: none.
Calls: UnitLoadService → `list` `POST /v1/unit-loads/list`, `create` `POST /v1/unit-loads`, `remove(id)` `DELETE /v1/unit-loads/{id}`.

### `/data-master/users` — Users
Purpose: user card grid with invite + detail modals (create gated by `isUserCreate`). Key UI: `PostView` (card mode), `UserCard`, `CreateUserModal`, `UserDetailModal`, Status, RangePicker + status Select filters. Dynamic segments: none.
Calls: user.service → `getUserPagination` `POST /v1/users/list`, `createUser` `POST /v1/users/invite`. (Detail modal uses `getUser`, status toggle `POST /v1/users/{id}/active`, delete `DELETE /v1/users/{id}`.)

### `/_locations` — Locations (advanced bulk mgmt)
Purpose: zone sidebar + multi-layout location table/map with bulk zone creation and per-location CRUD (gated by `isLocationCreate`/`isLocationUpdate`). Key UI: `MultiLayoutPostTable`, `ZoneSide`, `CreateZoneDrawer`, `CreateSingleLocationDrawer`, `EditLocationDrawer` (only when itemCount===0), `LocationDetailDrawer`, `PrintLocationsModal`, `LocationMapLayout`, Status. Dynamic segments: `zone` (query param via `useSearchParams`). Query keys: `["zone-list", filter]`, `["location-list", zoneId, timestamp]` (timestamp bump forces refetch after mutate).
Calls: zone.service → `getZonies` `POST /v1/warehouse-zones/list`, `createZone` `POST /v1/warehouse-zones`, `editZone` `PUT /v1/warehouse-zones/{id}`, `deleteZone` `DELETE /v1/warehouse-zones/{id}`; location.service → `getLocations` `POST /v1/warehouse-locations/list`, `createLocation` `POST /v1/warehouse-locations`, `updateLocation` `PUT /v1/warehouse-locations/{id}`, `getLocationById` `GET /v1/warehouse-locations/{id}`.

---

## Settings

### `/settings/system/operation-configuration` — Operation configuration
Purpose: manage inbound/outbound/process rules (auto-complete receipt note / put-away / picklist). Key UI: sticky-header Form, Save + Default-Restore Buttons (perm-gated), Spin; sub-components `RulesInbound`/`RulesOutbound`/`RulesProcess`. Dynamic segments: none. Logic: `useRules`.
Calls: rules.service → `getRulesConfigurations` `GET /v1/configurations`, `updateRulesConfigurations` `PUT /v1/configurations`, `defaultRulesConfigurations` `POST /v1/configurations/default`.

### `/settings/custom-fields/definitions` — Custom field definitions
Purpose: create/manage reusable custom-field templates (text/select/checkbox/radio/number). Key UI: `PostView`, Add-field Button, `FieldDrawer` (Form + Select/Input, type-dependent options), edit/delete actions. Dynamic segments: none. Logic: `useCustomFieldManagement`, `useFieldDrawer`.
Calls: custom.field.service → `getCustomFields` `POST /v1/custom-fields/list`, `createCustomField` `POST /v1/custom-fields`, `getCustomField` `GET /v1/custom-fields/{id}`, `updateCustomField` `PUT /v1/custom-fields/{id}`, `removeCustomField` `DELETE /v1/custom-fields/{id}`, `fieldVerification` `GET /v1/custom-fields/{id}/unique` (debounced uniqueness check).

### `/settings/custom-fields/[entity]` — Custom field → entity mapping
Purpose: map fields to an entity with drag-drop reorder; separate field vs signature tabs (signature only for some entities, e.g. PutAwayNote). Key UI: Tabs, Search, `DragDropContext`/`Droppable`/`Draggable` (react-beautiful-dnd) + `DragField`, `MapFieldDrawer`. Dynamic segments: `[entity]` (e.g. Receipt, PickList, PutAwayNote). Logic: `useFieldMapping`, `useFieldDrawer`.
Calls: custom.field.mapping.service → `getAllCustomFieldMappings` `POST /v1/custom-field-mapping/all`, `getCustomFieldMapping` `GET /v1/custom-field-mapping/{id}`, `createCustomFieldMapping` `POST /v1/custom-field-mapping`, `updateCustomFieldMapping` `PUT /v1/custom-field-mapping/{id}`, `removeCustomFieldMapping` `DELETE /v1/custom-field-mapping/{id}`, `resortCustomField` `PUT /v1/custom-field-mapping/{id}/re-sorting`; also custom.field.service `getAllUnMapped` `POST /v1/custom-fields/all/unmapped` (drawer field picker).

### `/settings/metadata/[entity]` — Metadata management
Purpose: manage bilingual (vi/en) enumeration metadata per entity type (product type/UOM/condition…). Key UI: `PageRight` split layout (`MetadataList` left, `ProductDetail` right), `DrawerSetting` create/edit Form (vi/en Inputs), Spin. Dynamic segments: `[entity]` (= metadata type). Logic: `useSettingMetadata`.
Calls: metadata.service → `getAllMetadata` `POST /v1/metadata/all`, `getMetaData` `GET /v1/metadata/{id}`, `createMetaData` `POST /v1/metadata`, `updateMetaData` `PUT /v1/metadata/{id}`, `deleteMetaData` `DELETE /v1/metadata/{id}` (and `getAllMetadataByType` / `reSyncMetaData` `POST /v1/metadata/re-sync` available).

### `/settings/roles-and-permissions` — Roles & permissions (list)
Purpose: card list of roles with view/edit/duplicate/delete. Key UI: `MultiLayoutPostTable`, `RoleCard`, Add-role Button, `DuplicateRoleModal` (embeds `CreateRoleForm`), delete confirm Modal. Dynamic segments: none. Logic: `useRolesAndPermissionsTable`.
Calls: role-permission.service → `getRoles` `POST /v1/roles/list` (with permissions), `deleteRole(id)` `DELETE /v1/roles/{id}` (duplicate → `createRole` `POST /v1/roles`).

### `/settings/roles-and-permissions/create` — Create role
Purpose: create role (name, description, granular permission tree). Key UI: vertical Form, Input, `CreateRoleForm` → `CreateRoleCard` permission accordion with Switch/Checkbox, Save Button, Spin. Dynamic segments: none. Logic: `useCreateRole` (flattens permission tree before submit).
Calls: role-permission.service → `createRole` `POST /v1/roles`.

### `/settings/roles-and-permissions/[roleId]` — Role detail
Purpose: read-only role view with Details + assigned-Users tabs. Key UI: Tabs (`RoleDetailTab` renders `CreateRoleForm` view-mode, `RoleUsersTab`), Spin, created-date icon. Dynamic segments: `[roleId]`. Logic: `useRoleDetail`.
Calls: role-permission.service → `getRoleDetail` `GET /v1/roles/{roleId}`, `getRoleUserDetail` `GET /v1/roles/{roleId}/users`.

### `/settings/roles-and-permissions/[roleId]/update` — Update role
Purpose: edit role name/description/permissions with sticky Save/Cancel footer. Key UI: `CreateRoleForm` editable, Input, Switch/Checkbox, `CreateRoleCard`, Spin. Dynamic segments: `[roleId]`. Logic: `useUpdateRole`.
Calls: role-permission.service → `getRoleDetail` `GET /v1/roles/{roleId}`, `updateRole(data)` `PUT /v1/roles/{roleId}`.

(Label/user-setting endpoints in `setting.service` — `/v1/labels/*`, `/v1/user-setting` — back column/label customization used by various tables; not a standalone page in scope.)

---

## Report

All report pages share the pattern: `PostTable` + filter bar (`RangePicker` date range + `CustomerSelect` for `EPartnerType.CUSTOMER`) + an `ExportDrawer` whose export button is permission-gated. Default sort usually `updatedAt`/date DESC. None have dynamic segments.

### `/report/transaction` — Transaction report
Purpose: inventory movement transactions. Key UI: PostTable, RangePicker (transactionDate), CustomerSelect, transaction-type Select. Filters: customerId, transactionType, transactionDate from/to.
Calls: report.service → `getTransactionReport` `POST /v1/reports/transaction`, `exportTransactionReport` `POST /v1/reports/transaction/export`.

### `/report/on-hand` — On-hand report
Purpose: current on-hand inventory by item/location/storage date. Key UI: PostTable, RangePicker (itemReceivedDate), CustomerSelect, Export Button → `ExportDrawer`.
Calls: report.service → `getReportOnHand` `POST /v1/reports/on-hand`, `exportReportOnHand` `POST /v1/reports/on-hand/export`.

### `/report/expiry-date` — Expiry-date report
Purpose: inventory by expiry date with remaining-days calc. Key UI: PostTable, RangePicker (expiryDate, dayjs startOf/endOf day), CustomerSelect, `ExportDrawer`.
Calls: report.service → `getExpiryDateReport` `POST /v1/reports/expiry-date`, `exportExpiryDateReport` `POST /v1/reports/expiry-date/export`.

### `/report/inventory-summary` — Inventory summary
Purpose: in-stock / available / pending-in / pending-out per item, with item-history drill-down. Key UI: PostTable, RangePicker (transactionDate), CustomerSelect, `ExportDrawer`, `ItemHistoryModal` (row action).
Calls: report.service → `getInventorySummaryReport` `POST /v1/reports/summary`, `exportInventorySummaryReport` `POST /v1/reports/summary/export`, `getStockInOutHistory` `POST /v1/reports/item-history` (modal).

### `/report/stock-in-out` — Stock-in-out report
Purpose: stock movements with transaction code + linked orders; qty color-coded in/out. Key UI: PostTable, RangePicker (transactionDate), CustomerSelect, `ExportDrawer`.
Calls: report.service → `getStockInOutReport` `POST /v1/reports/stock-in-out`, `exportStockInOutReport` `POST /v1/reports/stock-in-out/export`, `exportStockInOutHistory` `POST /v1/reports/item-history/export`.

---

## CRM partners

### `/crm/partners` — Partners list
Purpose: manage partners/customers; create modal + status filter. Key UI: `PostView` (table mode), `PartnerForm` Modal, status Select (`EPartnerStatus` ACTIVATED/DEACTIVATE). Create gated by `isPartnerCreate`; new partner defaults status=ACTIVATED, types=[CUSTOMER]; invalidates `partner-manager` on success. Dynamic segments: none.
Calls: partner.service → `getPartners` `POST /v1/partners/list`, `createPartner` `POST /v1/partners`; taxCodeApi.service → `getTaxCode` (external VietQR) for tax-code autofill.

### `/crm/partners/detail/[partnerId]` — Partner detail
Purpose: partner detail with edit + status toggle + delete. Key UI: `SlideView` two-panel (left `PartnerGeneral`, right `PartnerDetailTab` tabs), breadcrumb CRM > Partners > Details. Dynamic segments: `[partnerId]`. Logic: `usePartnerInfo`.
Calls: partner.service → `getPartner(partnerId)` `GET /v1/partners/{id}`, `updatePartner` `PUT /v1/partners/{id}` (status toggle), `deletePartner` `DELETE /v1/partners/{id}` (then redirect to `/crm/partners`).

---

## Printing

### `/printing/item-label-v2` — Item label printing v2
Purpose: configure and print item labels (barcode/RFID serials) for orders/items; Excel import + template download. Key UI: `PageHeader` (Search Order / Import / Print / Download Template), `ConfigForm` (Form.useWatch), `PrintItemTableList`, `SearchOrderDrawer`, `PrintItemLabelModal`, `InputSerialNumbersModal`, `ImportErrorModal`, `ExportTemplateLogic`; state shared via `PrintingLabelContext` (selectedOrders/selectedItems/importItems/inputtingItem/printConfig). Dynamic segments: none. Logic: `useLabelPrinting`.
Calls: no direct backend service in page.tsx — order/item data comes through `SearchOrderDrawer` (order services) and client-side serial generation (template `SN00000000` auto-increment); import config columns: Item Code, UOM, Quantity, Expiry Date, Serial Number (serial max 10 chars, unique).

---

## Public / auth flow

### `/(public)/driver-register` — Driver self-registration (public)
Purpose: unauthenticated driver check-in form with reCAPTCHA + file upload. Key UI: vertical Form (driverName, driverPhone [isPhone, max 10], licensePlate, purpose Select INBOUND/OUTBOUND, orderCode, customer, `DragAndDrop` attachment), invisible `ReCAPTCHA`, block primary submit Button. Search param: `tenantId`. Dynamic segments: none.
Calls: direct axios `POST {WMS_API_URL}/v1/public/checkings` with header `g-recaptcha-response` (corresponds to `checking-register.service.createPublicChekings`). On success → `/driver-register/{checkingId}?tenantId=...`.

### `/(public)/driver-register/[id]` — Registration QR / detail (public)
Purpose: show submitted registration + downloadable QR for queue check-in. Key UI: AntD `QRCode` (errorLevel L, size 290), `Flex` info layout, attachment preview (`DragAndDrop` preview mode), Download-PNG Button. Dynamic segments: `[id]`. Search param: `tenantId`.
Calls: checking-register.service → `getDetailPublicRegister(id, tenantId)` `GET /v1/public/checkings/{id}?tenantId={tenantId}` (`useQuery`, `refetchOnWindowFocus:false`).

### `/token` — OAuth token exchange / tenant selection
Purpose: handle IdP callback (`?code=`), exchange for JWT, select project/company, cache permissions, redirect. Key UI: full-screen loading spinner, `SelectProjectModal` (multi-project), `SelectCompanyModal` (SUPER_ADMIN). Search params: `code`, `callbackUrl` (default `/dashboard`). Dynamic segments: none.
Flow:
1. authenticate.service `getToken(code)` → IAM `POST /v2/auth/login/token`; store JWT in `localStorage.token`. If `type === SUPER_ADMIN` → open company modal; else fetch projects.
2. project.service `getProjects({ app: EApp.WMS })` → IAM `POST /v2/projects/all`. 0 → redirect `/access-denied`; 1 → auto-select, store `localStorage.project` (`{id,name,orgId,address,metadata}`); many → open project modal.
3. authenticate.service `getUserInfo({ token, projectId })` → IAM `GET /v2/user?projectId={id}&includePermissions=true` (passes `Authorization: token` header). Extracts `permissions` + `plugins`, writes cookies `PERMISSION_COOKIE` and `PLUGINS_COOKIE` (max-age 30 days; keys from `/configs`). Success → `callbackUrl` (or `/dashboard`); error → `/access-denied`.

localStorage keys set here drive the global axios interceptor: `token` → `Authorization` header, `project.id` → `X-TENANT-ID`.

### `/access-denied` — Access denied
Purpose: error page when no project/permission. Key UI: `NotFoundAnimationIcon` (400px) + `Link` back to `/`. No services. Dynamic segments: none.

(Also present, out of primary scope: top-level `[...not-found]` catch-all page, `app/[locale]/page.tsx` root redirect.)


---

# Operational Pages (Inbound / Outbound / Stock Control / Dashboard / Contact)

# WMS Web — Operational Pages (Migration Reference)

App: Next.js 14 (app router) + AntD 5 + React Query (`@tanstack/react-query`). All pages are `"use client"`, use `useBreadcrumb`, and most lists use the in-house `PostView` / `PostViewV2` / `PostTable` / `PrismaTable` wrappers (AntD Table + filter bar + search + pagination). Status tabs use the `useSegmentWithURL(...)` hook (AntD Segmented bound to a URL query param). Detail pages follow a consistent 2-column layout: a left info sidebar + a right tabbed/table panel.

Route base: `apps/wms-web/app/[locale]/(private)`. Web service files: `apps/wms-web/services/*.service.ts` (axios via `common-ui/.../httpClient`). All backend paths below are relative to the WMS API host; the lead/contact area uses a separate `httpClient/lead` instance (lead service host).

---

## Inbound

Service files: `inbound.order.service.ts` (+ `inbound-pro.service.ts`), `putAway.service.ts`, `receiptNote.service.ts`, `receipt.issues.service.ts`.

### `/inbound/orders` — Inbound order list
Purpose: List all inbound orders with status-segment tabs; view detail and manage the order lifecycle.
Key UI: `PostView` + AntD Table; `useSegmentWithURL` status tabs (count badges); filters = Customer (multi-select), Expected arrival date (RangePicker), Created date (RangePicker). Columns: Order No, Status, Expected Arrival, Customer, Shipping Carrier, Total Item Qty, QC Status, Actions.
Dynamic segments: none.
Calls (web service → backend):
- `inbound.order.service` → `POST /v1/inbound-orders/list`, `POST /v1/inbound-orders/count` (status counts), `POST /v1/inbound-orders/export`.
- (Pro variant) `inbound-pro.service` → `POST /v1/inbound-orders/pro/list`, `POST /v1/inbound-orders/pro/export`.

### `/inbound/orders/[orderId]` — Inbound order detail
Purpose: View a single inbound order (left summary card + right tabs); accept/cancel NEW orders, create/confirm receipt notes, raise receipt issues, complete the order (auto-creates putaway).
Key UI: 2-col layout. Left = `InboundOrderDetail` summary card (code, status badge, customer, ref no, carrier, expected/actual arrival, volume, items). Right = AntD `Tabs`: **Receipts** (table of receipt notes w/ status, storage date, LOT, inbound location, assignee, per-row action dropdown), **Tracking** (AntD Steps/timeline of activity). `ReviewOrderAlert` (Accept/Cancel) shown when status = NEW.
Dynamic segments: `[orderId]`.
Sub-views / modals (`_ui/`): `OrderItemsModal` (view/receive items, QC, link to issue), `ReceiptModal` (create/edit receipt note: item+qty, inbound location, storage date, attachments, inline issue modal), `PrintReceiptModal`, `PrintReceiptLabelModal` (barcode labels), `ReceiptIssueDetail` (issue list/detail). Receipt row actions: Edit/View attachments/Print/Print label/Delete; Complete button (warns putaway auto-creation).
Calls (web service → backend):
- `inbound.order.service` → `GET /v1/inbound-orders/{id}/detail`, `GET /v1/inbound-orders/{id}/tracking`, `POST .../{id}/accept`, `POST .../{id}/cancel`, `POST .../{id}/send`, `POST .../{id}/complete`, `POST .../{id}/create-complete-receipt`, `POST .../{id}/retry-wms`, `POST .../{id}/retry-tms`. (Create/edit list-page flow also: `POST /v1/inbound-orders`, `POST .../draft`, `PUT .../{id}`, `POST .../{id}/save`, `DELETE .../{id}`.)
- `receiptNote.service` → `GET /v1/receipt-notes/{id}/detail`, `GET /v1/receipt-notes/{id}` (quick view), `POST /v1/receipt-notes`, `POST /v1/receipt-notes/{inboundId}/receipt-note` (quick create), `PUT /v1/receipt-notes/{id}`, `PUT .../{id}/attachments`, `DELETE .../{id}`, `POST .../{id}/confirm`, `POST .../{id}/inprogress`, `POST .../{id}/complete`, `POST /v1/receipt-notes/complete`, `POST .../calc-remain`, `POST .../count` (RN status counts), `POST .../list|all|export|import`.
- `receipt.issues.service` → `POST /v1/receipt-issues/get`, `POST /v1/receipt-issues/all`, `POST /v1/receipt-issues`, `PUT /v1/receipt-issues/{issueId}`.

### `/inbound/putaway` — Putaway list
Purpose: List putaway notes with status-segment tabs; create new putaway and print putaway docs.
Key UI: `PostView` + AntD Table; status segments; filter = Assignee (multi-select). Columns: Putaway Code, Status, Assignee, Inbound Order link, Start/End dates, Total Item Qty, Processed % (color-coded), Actions (View + Print). `AddPutAwayModal` (select receipts via row-selection table + inbound location), `PrintPutawayModal`.
Dynamic segments: none.
Calls (web service → backend):
- `putAway.service` → `POST /v1/putaway-notes/list`, `POST /v1/putaway-notes/count`, `POST /v1/putaway-notes/export`, `POST /v1/putaway-notes/all`, `POST /v1/putaway-notes` (create).

### `/inbound/putaway/[putawayId]` — Putaway detail
Purpose: View a putaway (left info card + right item-allocation table); dispatch/start/complete and assign items to warehouse locations.
Key UI: 2-col Flex. Left = `PutawayInfo` (code, status badge, assignee select for NEW; buttons: Dispatch / Print / Start / Complete by state & self-assignee). Right = `PutawayItemList` (items w/ location assignments + actions). Warning Alert if current user ≠ assignee.
Dynamic segments: `[putawayId]`.
Sub-views / modals (`_ui/`): `PutawayLocationProModal` (allocate item across locations: `PutawayItemInfo`, `LocationItemsTable`, qty allocation, rules validation), `PutawayLocationModal` (basic), `PrintPutawayModal`, `AssigneeInplaceEdit`. Item actions: add/remove location, remove planning location.
Calls (web service → backend):
- `putAway.service` → `GET /v1/putaway-notes/{id}` , `GET .../{id}/detail`, `GET .../{id}/detail-suggest`, `PUT .../{id}` (update), `DELETE .../{id}`, `POST .../{id}/send` (dispatch), `POST .../{id}/start`, `POST .../{id}/complete`, `POST .../{id}/confirm`, `POST .../{id}/inProgress`, `PUT .../{id}/items` (update location), `PUT .../{id}/remove-location`, `PUT .../{id}/remove-planning`.

---

## Outbound

Service files: `outbound.order.service.ts`, `batch-order.service.ts`, `picklist.service.ts`, `packing.service.ts`, `delivery.note.service.ts` (+ `inventory.service`/`location.service` for stock-at-point lookups).

### `/outbound/orders` — Outbound order list
Purpose: List outbound orders by status-segment (NEW / ACCEPTED / PICKED / PACKED); bulk-create picklist / packing / delivery notes.
Key UI: AntD Table (`useOutboundOrderTable`); status segments via `useSegmentWithURL`; "All orders / B2B / B2C" type Select; context-aware row selection (ACCEPTED multi-select same-type → Create picklist; PICKED single-select → Create packing; PACKED multi-select same tenant/transport → Create delivery note); selection counter.
Dynamic segments: none.
Calls (web service → backend):
- `outbound.order.service` → `POST /v1/outbound-orders/list`, `POST /v1/outbound-orders/count`, `POST /v1/outbound-orders/export`, `POST /v1/outbound-orders/all`, `GET /v1/outbound-orders/shipping-carriers`.

### `/outbound/orders/b2b/[b2bId]` — B2B order detail
Purpose: View a B2B outbound order; accept/cancel NEW orders, item picking when ACCEPTED.
Key UI: 2-col layout. Left = `B2BDetail` card. Right = `Tabs`: **Item** (`OutBoundOrderItem` table; footer totals: SKU, Weight kg, Volume CBM; "Item picking" actions when ACCEPTED), **Tracking** (`TrackingOutbound`). `ReviewOrderAlert` for NEW.
Dynamic segments: `[b2bId]`.
Calls: `outbound.order.service` → `GET /v1/outbound-orders/{id}`, `GET .../{id}/tracking`, `POST .../{id}/accept`, `POST .../{id}/cancel`, `POST .../{id}/create-complete-picklist`; (create/edit flows: `POST /v1/outbound-orders`, `POST .../draft`, `PUT .../{id}`, `DELETE .../{id}`).

### `/outbound/orders/b2c/[b2cId]` — B2C order detail
Purpose: Same as B2B with COD tracking.
Key UI: identical layout; **Item** tab footer adds Total COD Amount (VND). `B2CDetail` sidebar.
Dynamic segments: `[b2cId]`.
Calls: same `outbound.order.service` endpoints as B2B detail.

### `/outbound/batch-orders` — Batch order list
Purpose: List batch orders (groups of orders) by status-segment; mirrors outbound-orders list selection logic.
Key UI: AntD Table (`useOutboundOrderTable`); status segments (`EBatchOrderStatus`); conditional row selection per status.
Dynamic segments: none.
Calls: `batch-order.service` (`BatchOrderService`) → `POST /v1/batch-orders/list`, `GET /v1/batch-orders/count`.

### `/outbound/batch-orders/[batchOrderId]` — Batch order detail
Purpose: View batch order; accept/cancel NEW; create single (split) orders within the batch.
Key UI: 2-col. Left = `BatchOrderDetail`. Right = `Tabs`: **Item** (`OutBoundOrderItem` + footer totals), **Single orders** (`SingleOrders` list; "Create single order" button when not COMPLETED & remaining qty & has permission → `CreateSingleOrderModal`). `ReviewOrderAlert` for NEW.
Dynamic segments: `[batchOrderId]`.
Calls: `batch-order.service` → `GET /v1/batch-orders/{id}`, `GET /v1/batch-orders/{id}/orders` (single orders), `PUT /v1/batch-orders/{id}` (update), `POST /v1/batch-orders/{id}/accept`, `POST /v1/batch-orders/{id}/cancel`, `DELETE /v1/batch-orders/{id}`. Single-order creation uses `outbound.order.service` create endpoints.

### `/outbound/picklist` — Picklist list
Purpose: List picklists (picking tasks) by status-segment; create picklist manually via drawer.
Key UI: AntD Table (`usePicklistPage`); status segments (`EPicklistStatus`); "Create picklist" → `CreatePicklistDrawer`.
Dynamic segments: none.
Calls: `picklist.service` → `POST /v1/picklists/list`, `POST /v1/picklists/count`, `POST /v1/picklists/export`, `POST /v1/picklists/all`, `POST /v1/picklists/import`, `POST /v1/picklists` (create).

### `/outbound/picklist/[id]` — Picklist detail
Purpose: Assign pick locations to items and drive the picklist workflow (NEW → assign assignee → dispatch → IN_PROGRESS → complete).
Key UI: 2-col. Left panel = status badge, Assignee select (pre-dispatch), Packing location `LocationSelect` (zone PACKING), read-only totals/dates, sticky buttons: Print / Dispatch (if !dispatched & items allocated) / Start (NEW & dispatched & self-assignee) / Complete (IN_PROGRESS & all picked). Right = `OutboundForm` (location assignment). `PrintPicklistModal`.
Dynamic segments: `[id]`.
Calls: `picklist.service` → `GET /v1/picklists/{id}/detail`, `PUT /v1/picklists/{id}` (update), `PUT .../{id}/update-locations`, `PUT .../{id}/assignees`, `POST .../{id}/send` (dispatch), `POST .../{id}/start`, `POST .../{id}/inProgress`, `POST .../{id}/confirm`, `POST .../{id}/complete`, `POST .../{id}/outbound-picked/{outboundId}`; stock lookup `POST /v1/inventories/all/at-point`.

### `/outbound/packing` — Packing list
Purpose: List packings (boxed items) by status-segment; bulk-print package barcodes; create packages.
Key UI: AntD Table (`usePackingManagement`); status segments (`EPackingStatus`); "All / B2B / B2C" type Select; multi-row selection; Print dropdown (Package barcode → `PrintPackingCode`); "Create packages" → `CreatePackingModal`.
Dynamic segments: none.
Calls: `packing.service` → `POST /v1/packings/list`, `POST /v1/packings/counting` (status counts), `POST /v1/packings` (create).

### `/outbound/packing/[packingId]` — Packing detail
Purpose: View a packing; start → complete workflow; print labels.
Key UI: 2-col. Left = `PackingGeneral` (details, Print Label, Start (NEW), Complete (IN_PROGRESS)). Right = `PackingItems` table (+ COD amount). `PrintPicklistModal` for label.
Dynamic segments: `[packingId]`.
Calls: `packing.service` → `GET /v1/packings/{id}`, `PUT /v1/packings/{id}/status/in-progress` (start), `PUT /v1/packings/{id}/completed` (complete).

### `/outbound/delivery-notes` — Delivery note list
Purpose: List delivery (handover) notes by status-segment; create new note via drawer.
Key UI: AntD Table (`useDeliveryNotes`); status segments (`EDeliveryNoteStatus`); "Create delivery note" → `CreateDeliveryNoteDrawer`.
Dynamic segments: none.
Calls: `delivery.note.service` → `POST /v1/delivery-notes/list`, `GET /v1/delivery-notes/counting`, `POST /v1/delivery-notes/export`, `POST /v1/delivery-notes` (create).

### `/outbound/delivery-notes/b2b/[deliveryId]` — B2B delivery note detail
Purpose: View B2B delivery note (orders list); confirm handover; print delivery/receipt docs.
Key UI: 2-col. Left = general info `DescriptionList` + status badge + Print dropdown + "Confirm handover" (when WAITING_FOR_DELIVER). Right = expandable AntD Table of outbound orders (`useDeliveryNoteB2B`, `expandedRowRender`). Modals: `PrintDeliveryNoteModal`, `PrintReceiptOfDeliveryModal`.
Dynamic segments: `[deliveryId]`.
Calls: `delivery.note.service` → `GET /v1/delivery-notes/{id}/detail`, `PUT /v1/delivery-notes/{id}` (update), `PUT /v1/delivery-notes/{id}/confirmation` (confirm handover).

### `/outbound/delivery-notes/b2c/[deliveryId]` — B2C delivery note detail
Purpose: Same as B2B for B2C orders.
Key UI: identical layout (`useDeliveryNoteB2C`); Modals: `PrintDeliveryNoteModal`, `PrintReceiptDeliveryModal` (B2C variant).
Dynamic segments: `[deliveryId]`.
Calls: same `delivery.note.service` endpoints as B2B detail.

---

## Stock Control

Service files: `stock.adjustment.service.ts`, `stock.transfer.service.ts`, `location.service.ts` / `inventory.service.ts` (item picker source). Item selection is NOT a modal — both Add forms use a left `LocationList` sidebar (collapsible warehouse locations, STORAGE/DAMAGED zones, AVAILABLE/OCCUPIED) whose `LocationItems` pull location inventory and add clicked items to a right-side `Form.List`. Shared `StockControlContext` provides the form ref + addPickedItem/removePickedItem.

### `/stock-control/stock-adjustment` — Stock adjustment list
Purpose: Paginated list of adjustment orders; navigate to detail / create new.
Key UI: `PostTable`. Columns: Adjustment Order (no/created/creator), Total SKU, Adjust Type+Reasons (ADJUST_IN/ADJUST_OUT, +/-), Remark, View. Filters: Created date (RangePicker), Created by (user multi-select), Adjust type. Add button gated by `isStockadjustmentCreate()`.
Dynamic segments: none.
Calls: `stock.adjustment.service` → `POST /v1/adjust-requests/list`.

### `/stock-control/stock-adjustment/add` — Create adjustment
Purpose: Build an adjustment order by picking inventory items from locations, setting adjust type/qty, remark + attachments.
Key UI: 2-col (left `LocationList` 386px; right `ItemInfoList` Form.List → `StockAdjustmentItemRow`/`...ItemForm`); bottom `GeneralInfo` (DragAndDrop ≤3 images/5MB + remark TextArea). "Confirm" → confirmation Modal ("not editable after confirmation"). On success → detail page.
Dynamic segments: none.
Calls: `stock.adjustment.service` → `POST /v1/inventories/adjust-requests` (pick items), `POST /v1/adjust-requests` (create); location items via `location.service`.

### `/stock-control/stock-adjustment/[stockAdjustmentId]` — Adjustment detail
Purpose: Read-only view of a completed adjustment.
Key UI: `SlideView` split — left `GeneralView` (createdBy, remark, attachments), right `AdjustmentView` (no, createdAt, items table).
Dynamic segments: `[stockAdjustmentId]`.
Calls: `stock.adjustment.service` → `GET /v1/adjust-requests/{id}`.

### `/stock-control/stock-transfer` — Stock transfer list
Purpose: Paginated list of transfer orders.
Key UI: `PostTable`. Columns: Transfer Order (no/created/creator), Total SKU, Total Transfer Qty, Remark, View. Filters: Created date, Created by. Add gated by `isStocktransferCreate()`.
Dynamic segments: none.
Calls: `stock.transfer.service` → `POST /v1/transfer-request/list`.

### `/stock-control/stock-transfer/add` — Create transfer
Purpose: Build a transfer by picking source-location items and assigning destination locations + quantities.
Key UI: same 2-col + GeneralInfo layout as adjustment add; "Confirm" → confirmation Modal; on success → detail.
Dynamic segments: none.
Calls: `stock.transfer.service` → `POST /v1/inventories/transfer-request` (pick items), `POST /v1/transfer-request` (create); location items via `location.service`.

### `/stock-control/stock-transfer/[stockTransferId]` — Transfer detail
Purpose: Read-only view of a completed transfer (source → destination locations).
Key UI: `SlideView` split — left `GeneralView`, right `TransferView` (items + newLocations table).
Dynamic segments: `[stockTransferId]`.
Calls: `stock.transfer.service` → `GET /v1/transfer-request/{id}`.

---

## Dashboard

Service file: `dashboard.service.ts`.

### `/dashboard` — Operations dashboard
Purpose: KPI overview + inbound/outbound statistics and top expired/damaged products.
Key UI: `OrverView` cards (Total order MoM, Total SKU, Customer), `StatisticChart` (inbound vs outbound chart) with `TimeSelect` (week), two status `Box` panels (Inbound: NEW/RECEIVING/RECEIVED/CANCELLED; Outbound: PACKING/PACKED/HANDOVER/CANCELLED) each with month `TimeSelect`, and two AntD `Table`s (Top 5 expired this month, Top 5 damaged). Logic in `_logic/useNewDashboard`.
Dynamic segments: none.
Calls: `dashboard.service` → `GET /v1/dashboard/overview`, `POST /v1/dashboard/statics`, `POST /v1/dashboard/statics-statuses`, `GET /v1/dashboard/expired-products/top-five`, `GET /v1/dashboard/damaged-products/top-five`.

---

## Driver Check-in

Service file: `checking.service.ts` (+ `checking-register.service.ts` for the public driver self-registration form).

### `/driver-check-in` — Driver check-in list
Purpose: Manage drivers registered at the warehouse; check in (assign dock) / check out; print the public QR registration form.
Key UI: `PostViewV2` (TABLE only, no add/filter/setting); status segments via `useSegmentWithURL` (`ECheckingStatus`, default NEW). Columns (`useDriverChecking`): no, status, checkedInAt, driverName, driverPhone, licensePlate, dock. `extraRight` = "Print QR code" button → `PrintCheckingModal`.
Dynamic segments: none.
Calls: `checking.service` → `POST /v1/checkings/list`, `GET /v1/checkings/counting`, `PUT /v1/checkings/{id}/checked-in` (assign dock), `PUT /v1/checkings/{id}/checked-out` (with issueCase). Public registration form (separate flow): `checking-register.service` → `POST /v1/public/checkings`, `GET /v1/public/checkings/{id}?tenantId=`.

---

## Contact (Lead)

Service files: `services/lead/*` — `lead.service.ts`, `lead.tenant.service.ts`, `main.industry.service.ts`, `sub.industry.service.ts` (uses the separate `httpClient/lead` instance → lead service host). Backend paths below are on the lead host.

### `/contact` — Contact search (tabbed)
Purpose: Lead/contact discovery and CRM-lite management.
Key UI: AntD `Tabs` with two children — **Suggest** (`Suggest`) and **My contacts** (`MyLead`). Both render `PrismaTable` (search + Main/Sub industry Select filters; sub-industry resets when main changes).
Dynamic segments: none.
Sub-views:
- **Suggest** tab: table of suggestable leads (Code, Company, Main/Sub industry, Name, Email, Phone, Job title) + per-row "Save" action (claims lead to tenant).
- **My contacts** tab: claimed leads with inline editable Type (HOT/WARM/COLD) and Status (NEW/CONNECTED) Selects, `AssigneeSelect`, and a "Report" action → `ReportModal` (reason select, e.g. PHONE_NOT_EXIST).
Calls:
- `lead.service` → `POST /v1/leads/list`.
- `lead.tenant.service` → `POST /v1/lead-tenant/list`, `POST /v1/lead-tenant` (saveLead/claim), `PUT /v1/lead-tenant/{id}` (update type/status/assignee), `POST /v1/lead-tenant/{leadId}/report`.
- `main.industry.service` → `POST /v1/main-industries/all`, `POST /v1/main-industries/all-by-tenant`.
- `sub.industry.service` → `POST /v1/sub-industries/all`, `POST /v1/sub-industries/all-by-tenant`.

### `/contact/suggest` — Suggest (standalone)
Purpose: Standalone page rendering the same `Suggest` component as the Contact "Suggest" tab.
Key UI / Calls: identical to the Suggest sub-view above (`lead.service`, `main/sub.industry.service`, `lead.tenant.service` saveLead).
Dynamic segments: none.

### `/contact/my-contacts` — My contacts (standalone)
Purpose: Standalone page rendering the same `MyLead` component as the Contact "My contacts" tab.
Key UI / Calls: identical to the My contacts sub-view above (`lead.tenant.service` list/update/report, `main/sub.industry.service` by-tenant).
Dynamic segments: none.
