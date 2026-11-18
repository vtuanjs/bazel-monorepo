-- name: GetInboundOrderByID :one
SELECT * FROM inbound_orders WHERE id = @id AND org_id = @org_id AND deleted_at IS NULL;

-- name: InsertInboundOrder :one
INSERT INTO inbound_orders (
  id, org_id, code, warehouse_code, warehouse, transporter, transportation, general,
  total_count, total_gross_weight, total_volume, total_value, remark, wms_status,
  source, ref_oms, allow_create_receipt_note, created_by_id, updated_by_id
) VALUES (
  @id, @org_id, @code, @warehouse_code, @warehouse, @transporter, @transportation, @general,
  @total_count, @total_gross_weight, @total_volume, @total_value, @remark, @wms_status,
  @source, @ref_oms, @allow_create_receipt_note, @created_by_id, @updated_by_id
)
RETURNING *;

-- name: UpdateInboundOrder :one
UPDATE inbound_orders
SET wms_status = @wms_status, qc_status = @qc_status, updated_by_id = @updated_by_id,
    updated_at = @updated_at, version = @new_version
WHERE id = @id AND org_id = @org_id AND version = @version
RETURNING *;

-- name: ListInboundOrders :many
SELECT * FROM inbound_orders
WHERE org_id = @org_id AND deleted_at IS NULL
  AND (code ILIKE '%' || @search || '%' OR warehouse_code ILIKE '%' || @search || '%') -- :if @search
  AND wms_status = @wms_status -- :if @wms_status
  AND source = @source -- :if @source
ORDER BY created_at DESC
LIMIT @lmt OFFSET @off;

-- name: CountInboundOrders :one
SELECT COUNT(*) FROM inbound_orders
WHERE org_id = @org_id AND deleted_at IS NULL
  AND (code ILIKE '%' || @search || '%' OR warehouse_code ILIKE '%' || @search || '%') -- :if @search
  AND wms_status = @wms_status -- :if @wms_status
  AND source = @source -- :if @source
;

-- name: InsertInboundOrderItem :one
INSERT INTO inbound_order_items (
  id, org_id, inbound_order_id, seq, batch_no, code, name, sku, barcode, uom, package_hu,
  item_count, unit_value, total_value, gross_weight, volume, production_date, shelf_life,
  expiry_date, product_dimension, product_type, measure
) VALUES (
  @id, @org_id, @inbound_order_id, @seq, @batch_no, @code, @name, @sku, @barcode, @uom, @package_hu,
  @item_count, @unit_value, @total_value, @gross_weight, @volume, @production_date, @shelf_life,
  @expiry_date, @product_dimension, @product_type, @measure
)
RETURNING *;

-- name: ListInboundOrderItemsByParent :many
SELECT * FROM inbound_order_items
WHERE org_id = @org_id AND inbound_order_id = @inbound_order_id
ORDER BY seq ASC;
