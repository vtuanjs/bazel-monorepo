-- name: GetOutboundOrderByID :one
SELECT * FROM outbound_orders WHERE id = @id AND org_id = @org_id AND deleted_at IS NULL;

-- name: InsertOutboundOrder :one
INSERT INTO outbound_orders (
  id, org_id, code, warehouse_code, general, total_count, total_gross_weight, total_value,
  total_volume, remark, wms_status, ref_oms, source, allow_create_picklist, outbound_location,
  type, priority, priority_number, note, transportation, total_cod, "from", "to", eta, etd,
  customer, batch_order, batch_order_id, created_by_id, updated_by_id
) VALUES (
  @id, @org_id, @code, @warehouse_code, @general, @total_count, @total_gross_weight, @total_value,
  @total_volume, @remark, @wms_status, @ref_oms, @source, @allow_create_picklist, @outbound_location,
  @type, @priority, @priority_number, @note, @transportation, @total_cod, @from_ref, @to_ref, @eta, @etd,
  @customer, @batch_order, @batch_order_id, @created_by_id, @updated_by_id
)
RETURNING *;

-- name: UpdateOutboundOrder :one
UPDATE outbound_orders
SET wms_status = @wms_status, updated_by_id = @updated_by_id,
    updated_at = @updated_at, version = @new_version
WHERE id = @id AND org_id = @org_id AND version = @version
RETURNING *;

-- name: ListOutboundOrders :many
SELECT * FROM outbound_orders
WHERE org_id = @org_id AND deleted_at IS NULL
  AND (code ILIKE '%' || @search || '%' OR warehouse_code ILIKE '%' || @search || '%') -- :if @search
  AND wms_status = @wms_status -- :if @wms_status
  AND source = @source -- :if @source
ORDER BY created_at DESC
LIMIT @lmt OFFSET @off;

-- name: CountOutboundOrders :one
SELECT COUNT(*) FROM outbound_orders
WHERE org_id = @org_id AND deleted_at IS NULL
  AND (code ILIKE '%' || @search || '%' OR warehouse_code ILIKE '%' || @search || '%') -- :if @search
  AND wms_status = @wms_status -- :if @wms_status
  AND source = @source -- :if @source
;

-- name: InsertOutboundOrderItem :one
INSERT INTO outbound_order_items (
  id, org_id, outbound_order_id, seq, outbound_method, code, name, sku, barcode, uom, package_hu,
  item_count, unit_value, total_value, gross_weight, volume, production_date, shelf_life,
  expiry_date, product_dimension, product_type, measure
) VALUES (
  @id, @org_id, @outbound_order_id, @seq, @outbound_method, @code, @name, @sku, @barcode, @uom, @package_hu,
  @item_count, @unit_value, @total_value, @gross_weight, @volume, @production_date, @shelf_life,
  @expiry_date, @product_dimension, @product_type, @measure
)
RETURNING *;

-- name: ListOutboundOrderItemsByParent :many
SELECT * FROM outbound_order_items
WHERE org_id = @org_id AND outbound_order_id = @outbound_order_id
ORDER BY seq ASC;
