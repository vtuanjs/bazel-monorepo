-- name: ListOnHand :many
SELECT id, item_code, item_name, item_package_hu, batch_no, lot_no, customer_id, customer_code,
       quantity, volume, weight, item_expiry_date, item_received_date, ref_id, ref_code
FROM inventories
WHERE 1 = 1
  AND org_id = @org_id
  AND deleted_at IS NULL
  AND item_code = @item_code -- :if @item_code
  AND customer_code = @customer_code -- :if @customer_code
  AND (item_code ILIKE @search OR item_name ILIKE @search) -- :if @search
  AND item_received_date >= @date_from -- :if @date_from
  AND item_received_date <= @date_to -- :if @date_to
ORDER BY created_at DESC
LIMIT @limit_val OFFSET @offset_val;

-- name: CountOnHand :one
SELECT COUNT(*) AS count
FROM inventories
WHERE 1 = 1
  AND org_id = @org_id
  AND deleted_at IS NULL
  AND item_code = @item_code -- :if @item_code
  AND customer_code = @customer_code -- :if @customer_code
  AND (item_code ILIKE @search OR item_name ILIKE @search) -- :if @search
  AND item_received_date >= @date_from -- :if @date_from
  AND item_received_date <= @date_to -- :if @date_to
;

-- name: SummaryByItem :many
-- Aggregate on-hand totals per item_code, filtered by the shared report filter.
SELECT item_code,
       COALESCE(SUM(quantity), 0)::numeric AS total_quantity,
       COALESCE(SUM(volume), 0)::numeric   AS total_volume,
       COALESCE(SUM(weight), 0)::numeric   AS total_weight
FROM inventories
WHERE 1 = 1
  AND org_id = @org_id
  AND deleted_at IS NULL
  AND item_code = @item_code -- :if @item_code
  AND customer_code = @customer_code -- :if @customer_code
GROUP BY item_code
ORDER BY item_code ASC;

-- name: ListTransactions :many
SELECT id, item_code, type, quantity, location_code, ref_code, transaction_id, created_at
FROM inventory_trans
WHERE 1 = 1
  AND org_id = @org_id
  AND deleted_at IS NULL
  AND item_code = @item_code -- :if @item_code
  AND type = @type -- :if @type
  AND created_at >= @date_from -- :if @date_from
  AND created_at <= @date_to -- :if @date_to
ORDER BY created_at DESC
LIMIT @limit_val OFFSET @offset_val;

-- name: CountTransactions :one
SELECT COUNT(*) AS count
FROM inventory_trans
WHERE 1 = 1
  AND org_id = @org_id
  AND deleted_at IS NULL
  AND item_code = @item_code -- :if @item_code
  AND type = @type -- :if @type
  AND created_at >= @date_from -- :if @date_from
  AND created_at <= @date_to -- :if @date_to
;

-- name: ListExpiryDate :many
SELECT id, item_code, item_name, batch_no, lot_no, quantity, item_expiry_date, item_received_date
FROM inventories
WHERE 1 = 1
  AND org_id = @org_id
  AND deleted_at IS NULL
  AND item_expiry_date IS NOT NULL
  AND item_code = @item_code -- :if @item_code
  AND customer_code = @customer_code -- :if @customer_code
  AND item_expiry_date >= @date_from -- :if @date_from
  AND item_expiry_date <= @date_to -- :if @date_to
ORDER BY item_expiry_date ASC
LIMIT @limit_val OFFSET @offset_val;

-- name: CountExpiryDate :one
SELECT COUNT(*) AS count
FROM inventories
WHERE 1 = 1
  AND org_id = @org_id
  AND deleted_at IS NULL
  AND item_expiry_date IS NOT NULL
  AND item_code = @item_code -- :if @item_code
  AND customer_code = @customer_code -- :if @customer_code
  AND item_expiry_date >= @date_from -- :if @date_from
  AND item_expiry_date <= @date_to -- :if @date_to
;

-- name: ListItemHistory :many
-- Same shape as ListTransactions but item_code is required (caller always
-- supplies it; there is no `-- :if` guard on that line).
SELECT id, item_code, type, quantity, location_code, ref_code, transaction_id, created_at
FROM inventory_trans
WHERE 1 = 1
  AND org_id = @org_id
  AND deleted_at IS NULL
  AND item_code = @item_code
  AND created_at >= @date_from -- :if @date_from
  AND created_at <= @date_to -- :if @date_to
ORDER BY created_at DESC
LIMIT @limit_val OFFSET @offset_val;

-- name: CountItemHistory :one
SELECT COUNT(*) AS count
FROM inventory_trans
WHERE 1 = 1
  AND org_id = @org_id
  AND deleted_at IS NULL
  AND item_code = @item_code
  AND created_at >= @date_from -- :if @date_from
  AND created_at <= @date_to -- :if @date_to
;

-- name: StockInOutByItem :many
-- Per-item in/out totals reconstructed from the signed ledger: "in" sums the
-- positive deltas, "out" sums the negative deltas (already-signed per
-- EInventoryTransType.signed).
SELECT item_code,
       COALESCE(SUM(quantity) FILTER (WHERE quantity > 0), 0)::numeric AS total_in,
       COALESCE(SUM(quantity) FILTER (WHERE quantity < 0), 0)::numeric AS total_out
FROM inventory_trans
WHERE 1 = 1
  AND org_id = @org_id
  AND deleted_at IS NULL
  AND item_code = @item_code -- :if @item_code
  AND created_at >= @date_from -- :if @date_from
  AND created_at <= @date_to -- :if @date_to
GROUP BY item_code
ORDER BY item_code ASC;
