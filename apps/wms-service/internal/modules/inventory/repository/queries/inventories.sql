-- name: GetInventoryByID :one
SELECT id, org_id, item_received_date, batch_no, customer_id, customer_code, item_code,
       item_package_hu, item_name, item_production_date, item_expiry_date, quantity,
       ref_id, ref_code, lot_no, volume, weight,
       created_at, updated_at, created_by_id, updated_by_id, deleted_at, version
FROM inventories
WHERE id = @id
  AND deleted_at IS NULL
LIMIT 1;

-- name: GetInventoryByIDForUpdate :one
SELECT id, org_id, item_received_date, batch_no, customer_id, customer_code, item_code,
       item_package_hu, item_name, item_production_date, item_expiry_date, quantity,
       ref_id, ref_code, lot_no, volume, weight,
       created_at, updated_at, created_by_id, updated_by_id, deleted_at, version
FROM inventories
WHERE id = @id
  AND deleted_at IS NULL
LIMIT 1
FOR UPDATE;

-- name: InsertInventory :one
INSERT INTO inventories (
    id, org_id, item_received_date, batch_no, customer_id, customer_code, item_code,
    item_package_hu, item_name, item_production_date, item_expiry_date, quantity,
    ref_id, ref_code, lot_no, volume, weight, created_by_id, updated_by_id
) VALUES (
    @id, @org_id, @item_received_date, @batch_no, @customer_id, @customer_code, @item_code,
    @item_package_hu, @item_name, @item_production_date, @item_expiry_date, @quantity,
    @ref_id, @ref_code, @lot_no, @volume, @weight, @created_by_id, @updated_by_id
)
ON CONFLICT (id) DO UPDATE
SET quantity      = EXCLUDED.quantity,
    volume        = EXCLUDED.volume,
    weight        = EXCLUDED.weight,
    updated_at    = now(),
    updated_by_id = EXCLUDED.updated_by_id,
    version       = inventories.version + 1
RETURNING id, org_id, item_received_date, batch_no, customer_id, customer_code, item_code,
          item_package_hu, item_name, item_production_date, item_expiry_date, quantity,
          ref_id, ref_code, lot_no, volume, weight,
          created_at, updated_at, created_by_id, updated_by_id, deleted_at, version;

-- name: UpdateInventoryBalance :one
UPDATE inventories
SET quantity      = @quantity,
    volume        = @volume,
    weight        = @weight,
    updated_at    = now(),
    updated_by_id = @updated_by_id,
    version       = version + 1
WHERE id = @id
  AND deleted_at IS NULL
RETURNING id, org_id, item_received_date, batch_no, customer_id, customer_code, item_code,
          item_package_hu, item_name, item_production_date, item_expiry_date, quantity,
          ref_id, ref_code, lot_no, volume, weight,
          created_at, updated_at, created_by_id, updated_by_id, deleted_at, version;

-- name: ListInventoryStock :many
SELECT id, org_id, item_code, item_name, item_package_hu, customer_id, customer_code,
       batch_no, lot_no, item_expiry_date, item_received_date, quantity
FROM inventories
WHERE org_id = @org_id
  AND deleted_at IS NULL
  AND quantity > 0
  AND item_code = @item_code -- :if @item_code
  AND customer_id = @customer_id -- :if @customer_id
ORDER BY item_expiry_date ASC NULLS LAST, created_at ASC
LIMIT @limit_val OFFSET @offset_val;

-- name: CountInventoryStock :one
SELECT COUNT(*) AS count
FROM inventories
WHERE org_id = @org_id
  AND deleted_at IS NULL
  AND quantity > 0
  AND item_code = @item_code -- :if @item_code
  AND customer_id = @customer_id -- :if @customer_id
;
