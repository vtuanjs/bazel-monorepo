-- name: GetTransferRequestByID :one
SELECT * FROM transfer_requests WHERE id = @id AND org_id = @org_id AND deleted_at IS NULL;

-- name: InsertTransferRequest :one
INSERT INTO transfer_requests (id, org_id, code, remark, created_by_id, updated_by_id)
VALUES (@id, @org_id, @code, @remark, @created_by_id, @updated_by_id)
RETURNING *;

-- name: ListTransferRequests :many
SELECT * FROM transfer_requests
WHERE org_id = @org_id AND deleted_at IS NULL
ORDER BY created_at DESC
LIMIT @lmt OFFSET @off;

-- name: CountTransferRequests :one
SELECT COUNT(*) FROM transfer_requests WHERE org_id = @org_id AND deleted_at IS NULL;

-- name: InsertTransferRequestItem :one
INSERT INTO transfer_request_items (
  id, org_id, transfer_request_id, seq, item_code, name, sku, uom, package_hu,
  quantity, from_location, to_location, inventory_id, data,
  created_by_id, updated_by_id
) VALUES (
  @id, @org_id, @transfer_request_id, @seq, @item_code, @name, @sku, @uom, @package_hu,
  @quantity, @from_location, @to_location, @inventory_id, @data,
  @created_by_id, @updated_by_id
)
RETURNING *;

-- name: ListTransferRequestItemsByParent :many
SELECT * FROM transfer_request_items
WHERE org_id = @org_id AND transfer_request_id = @transfer_request_id AND deleted_at IS NULL
ORDER BY seq ASC;
