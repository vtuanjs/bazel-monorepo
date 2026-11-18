-- name: GetWarehouseLocationByID :one
SELECT * FROM warehouse_locations WHERE id = @id AND org_id = @org_id AND deleted_at IS NULL;

-- name: InsertWarehouseLocation :one
INSERT INTO warehouse_locations (id, org_id, warehouse_zone_id, name, code, row_no, column_no, level_no, remark, created_by_id, updated_by_id)
VALUES (@id, @org_id, @warehouse_zone_id, @name, @code, @row_no, @column_no, @level_no, @remark, @created_by_id, @updated_by_id)
RETURNING *;

-- name: UpdateWarehouseLocation :one
UPDATE warehouse_locations
SET name = @name, row_no = @row_no, column_no = @column_no, level_no = @level_no, remark = @remark,
    updated_by_id = @updated_by_id, updated_at = @updated_at, version = @new_version
WHERE id = @id AND org_id = @org_id AND version = @version AND deleted_at IS NULL
RETURNING *;

-- name: DeleteWarehouseLocation :one
UPDATE warehouse_locations
SET deleted_at = @deleted_at, updated_by_id = @updated_by_id, updated_at = @updated_at, version = @new_version
WHERE id = @id AND org_id = @org_id AND version = @version AND deleted_at IS NULL
RETURNING *;

-- name: ListWarehouseLocations :many
SELECT * FROM warehouse_locations
WHERE org_id = @org_id
  AND warehouse_zone_id = @warehouse_zone_id -- :if @warehouse_zone_id
AND deleted_at IS NULL
ORDER BY created_at DESC
LIMIT @lmt OFFSET @off;

-- name: CountWarehouseLocations :one
SELECT COUNT(*) FROM warehouse_locations
WHERE org_id = @org_id
  AND warehouse_zone_id = @warehouse_zone_id -- :if @warehouse_zone_id
AND deleted_at IS NULL;
