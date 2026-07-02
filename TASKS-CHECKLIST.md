# WMS Re-Platform — Dependency-Ordered Checklist

> Topologically sorted from `task.json`. Do items top-to-bottom; anything in the same **Wave** has no dependency on each other and can run in parallel.


## Wave 0  ·  2 task(s) — parallelizable

- [x] **wms-0.1-scaffold-service** (P0 · foundation) — Scaffold apps/wms-service (cmd/api, config, health rpc, IAM-delegated auth interceptor)
      ↳ deps: —
- [x] **wms-0.2-proto-common** (P0 · shared) — proto/wms/v1/common.proto shared messages
      ↳ deps: —

## Wave 1  ·  4 task(s) — parallelizable

- [x] **wms-0.3-web-shell** (P0 · web) — apps/wms-web shell: login/token/org-select + AppLayout
      ↳ deps: wms-0.1-scaffold-service
- [x] **wms-0.4-counter** (P0 · backend-module) — counter module (internal code minting; no public API)
      ↳ deps: wms-0.1-scaffold-service
- [x] **wms-1.8-storage-warehouse** (P1 · backend-module) — storage + warehouse rpcs (no tables)
      ↳ deps: wms-0.1-scaffold-service
- [x] **wms-5.4-upload** (P5 · backend-module) — upload module (S3 presign; web-relevant rpcs) [SKIPPED: both upload.proto rpcs are Mobile*, deferred; StorageService.CreateStorageLink from wms-1.8 covers web presign]
      ↳ deps: wms-0.1-scaffold-service

## Wave 2  ·  8 task(s) — parallelizable

- [x] **wms-1.0-attachments-shared** (P1 · shared) — Shared attachments table + helper
      ↳ deps: wms-0.4-counter
- [x] **wms-1.1-product** (P1 · backend-module) — product module (synced from OMS; read-only API)
      ↳ deps: wms-0.4-counter
- [x] **wms-1.2-product-group** (P1 · backend-module) — product_group module
      ↳ deps: wms-0.4-counter
- [x] **wms-1.4-label** (P1 · backend-module) — label module
      ↳ deps: wms-0.4-counter
- [x] **wms-1.5-warehouse-zone** (P1 · backend-module) — warehouse_zone module (+ row/column/level grid ops)
      ↳ deps: wms-0.4-counter
- [x] **wms-1.7-point** (P1 · backend-module) — point module (geo; plain lat/lon, no PostGIS)
      ↳ deps: wms-0.4-counter
- [x] **wms-2.4-unit-load** (P2 · backend-module) — unit_load module (items JSONB)
      ↳ deps: wms-0.4-counter
- [x] **wms-5.1-iam-projections** (P5 · projection) — user/role/company projections (call iam-service; no tables)
      ↳ deps: wms-1.8-storage-warehouse

## Wave 3  ·  3 task(s) — parallelizable

- [x] **wms-1.3-partner** (P1 · backend-module) — partner module
      ↳ deps: wms-0.4-counter, wms-1.0-attachments-shared
- [x] **wms-1.6-warehouse-location** (P1 · backend-module) — warehouse_location module (+ warehouse_location_items child)
      ↳ deps: wms-1.5-warehouse-zone
- [x] **wms-3.5-checking** (P3 · backend-module) — checking module (gate control; includes PUBLIC unauth rpcs)
      ↳ deps: wms-1.0-attachments-shared

## Wave 4  ·  4 task(s) — parallelizable

- [ ] **wms-1.9-web-master-data** (P1 · web) — wms-web pages: master data & warehouse
      ↳ deps: wms-1.1-product, wms-1.2-product-group, wms-1.3-partner, wms-1.4-label, wms-1.5-warehouse-zone, wms-1.6-warehouse-location, wms-1.7-point
- [x] **wms-2.1-inventory** (P2 · backend-module) — inventory module (+ inventory_trans ledger + inventory_period)
      ↳ deps: wms-1.6-warehouse-location
- [ ] **wms-6.2-consumer-iam** (P6 · integration) — consumer.iam (PROJECT_CREATED org bootstrap; PROJECT_CONNECTED partner)
      ↳ deps: wms-1.5-warehouse-zone, wms-1.3-partner
- [ ] **wms-6.3-consumer-platform** (P6 · integration) — consumer.platform (warehouse-contract created/deleted -> partner sync)
      ↳ deps: wms-1.3-partner

## Wave 5  ·  7 task(s) — parallelizable

- [x] **wms-2.2-adjust-request** (P2 · backend-module) — adjust_request module (+ adjust_request_items child)
      ↳ deps: wms-2.1-inventory, wms-1.0-attachments-shared
- [x] **wms-2.3-transfer-request** (P2 · backend-module) — transfer_request module (+ transfer_request_items child with data jsonb overflow)
      ↳ deps: wms-2.1-inventory
- [x] **wms-3.1-inbound-order** (P3 · backend-module) — inbound_order module (+ inbound_order_items child)
      ↳ deps: wms-2.1-inventory, wms-1.0-attachments-shared
- [x] **wms-4.1-outbound-order** (P4 · backend-module) — outbound_order module (+ outbound_order_items child)
      ↳ deps: wms-2.1-inventory, wms-1.0-attachments-shared
- [x] **wms-5.2-report** (P5 · backend-module) — report module (read-only over inventory tables; computed live)
      ↳ deps: wms-2.1-inventory
- [ ] **wms-6.5-consumer-message** (P6 · integration) — consumer.message (synchronous RPC-style data exposure) [SKIPPED THIS ROUND: consumer, out of backend-only scope]
      ↳ deps: wms-2.1-inventory
- [ ] **wms-6.6-cron-job** (P6 · integration) — cron.job (daily inventory_period; 30-min draft-checking cleanup) [SKIPPED THIS ROUND: no existing cron library/pattern in repo to mirror despite plan note; needs a scoping decision before building from scratch]
      ↳ deps: wms-2.1-inventory, wms-3.5-checking

## Wave 6  ·  7 task(s) — parallelizable

- [ ] **wms-2.5-web-inventory** (P2 · web) — wms-web pages: inventory & stock control
      ↳ deps: wms-2.1-inventory, wms-2.2-adjust-request, wms-2.3-transfer-request, wms-2.4-unit-load
- [ ] **wms-3.2-receipt-note** (P3 · backend-module) — receipt_note module (+ receipt_note_items child)
      ↳ deps: wms-3.1-inbound-order
- [ ] **wms-3.3-receipt-issue** (P3 · backend-module) — receipt_issue module (no line items)
      ↳ deps: wms-3.1-inbound-order
- [ ] **wms-4.2-batch-order** (P4 · backend-module) — batch_order module (+ batch_order_items child; NO unique code)
      ↳ deps: wms-4.1-outbound-order
- [ ] **wms-4.3-picklist** (P4 · backend-module) — picklist module (+ picklist_outbound_orders + picklist_items + picklist_item_locations)
      ↳ deps: wms-4.1-outbound-order, wms-1.6-warehouse-location
- [ ] **wms-5.3-dashboard** (P5 · backend-module) — dashboard module (aggregations)
      ↳ deps: wms-2.1-inventory, wms-3.1-inbound-order, wms-4.1-outbound-order
- [ ] **wms-6.1-consumer-oms** (P6 · integration) — consumer.oms (InboundOrder/OutboundOrder/Product create/cancel/update)
      ↳ deps: wms-1.1-product, wms-3.1-inbound-order, wms-4.1-outbound-order

## Wave 7  ·  3 task(s) — parallelizable

- [ ] **wms-3.4-put-away** (P3 · backend-module) — put_away module (+ put_away_items + put_away_item_locations children)
      ↳ deps: wms-3.2-receipt-note, wms-1.6-warehouse-location
- [ ] **wms-4.4-packing** (P4 · backend-module) — packing module (items JSONB)
      ↳ deps: wms-4.3-picklist
- [ ] **wms-5.5-web-admin-reporting** (P5 · web) — wms-web pages: admin (user/role/company) + reports + dashboard
      ↳ deps: wms-5.1-iam-projections, wms-5.2-report, wms-5.3-dashboard

## Wave 8  ·  3 task(s) — parallelizable

- [ ] **wms-3.6-web-inbound** (P3 · web) — wms-web pages: inbound + public driver register
      ↳ deps: wms-3.1-inbound-order, wms-3.2-receipt-note, wms-3.3-receipt-issue, wms-3.4-put-away, wms-3.5-checking
- [ ] **wms-4.5-delivery-note** (P4 · backend-module) — delivery_note module (outbound_orders + items JSONB)
      ↳ deps: wms-4.4-packing
- [ ] **wms-6.4-consumer-wms** (P6 · integration) — consumer.wms (internal state cascades)
      ↳ deps: wms-4.3-picklist, wms-4.4-packing, wms-3.4-put-away, wms-2.1-inventory

## Wave 9  ·  1 task(s) — parallelizable

- [ ] **wms-4.6-web-outbound** (P4 · web) — wms-web pages: outbound
      ↳ deps: wms-4.1-outbound-order, wms-4.2-batch-order, wms-4.3-picklist, wms-4.4-packing, wms-4.5-delivery-note
