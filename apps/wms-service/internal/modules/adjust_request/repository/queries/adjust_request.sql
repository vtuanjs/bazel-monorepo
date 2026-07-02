-- name: GetAdjustRequestByID :one
SELECT * FROM adjust_requests WHERE id = @id AND org_id = @org_id AND deleted_at IS NULL;

-- name: InsertAdjustRequest :one
INSERT INTO adjust_requests (id, org_id, code, remark, created_by_id, updated_by_id)
VALUES (@id, @org_id, @code, @remark, @created_by_id, @updated_by_id)
RETURNING *;

-- name: ListAdjustRequests :many
SELECT * FROM adjust_requests
WHERE org_id = @org_id AND deleted_at IS NULL
ORDER BY created_at DESC
LIMIT @lmt OFFSET @off;

-- name: CountAdjustRequests :one
SELECT COUNT(*) FROM adjust_requests WHERE org_id = @org_id AND deleted_at IS NULL;

-- name: InsertAdjustRequestItem :one
INSERT INTO adjust_request_items (
  id, org_id, adjust_request_id, seq, code, name, sku, package_hu, location,
  system_quantity, cbm, adjust_type, adjust_quantity, final_quantity, reason,
  remark, adjust_expiry_date, inventory_id, created_by_id, updated_by_id
) VALUES (
  @id, @org_id, @adjust_request_id, @seq, @code, @name, @sku, @package_hu, @location,
  @system_quantity, @cbm, @adjust_type, @adjust_quantity, @final_quantity, @reason,
  @remark, @adjust_expiry_date, @inventory_id, @created_by_id, @updated_by_id
)
RETURNING *;

-- name: ListAdjustRequestItemsByParent :many
SELECT * FROM adjust_request_items
WHERE org_id = @org_id AND adjust_request_id = @adjust_request_id AND deleted_at IS NULL
ORDER BY seq ASC;
