-- name: GetWarehouseZoneByID :one
SELECT * FROM warehouse_zones
WHERE id = @id AND org_id = @org_id AND deleted_at IS NULL;

-- name: InsertWarehouseZone :one
INSERT INTO warehouse_zones (id, org_id, name, code, remark, total_rows, total_columns, total_levels, created_by_id, updated_by_id)
VALUES (@id, @org_id, @name, @code, @remark, @total_rows, @total_columns, @total_levels, @created_by_id, @updated_by_id)
RETURNING *;

-- name: UpdateWarehouseZone :one
UPDATE warehouse_zones
SET name = @name, remark = @remark, total_rows = @total_rows, total_columns = @total_columns, total_levels = @total_levels,
    updated_by_id = @updated_by_id, updated_at = @updated_at, version = @new_version
WHERE id = @id AND org_id = @org_id AND version = @version AND deleted_at IS NULL
RETURNING *;

-- name: DeleteWarehouseZone :one
UPDATE warehouse_zones
SET deleted_at = @deleted_at, updated_by_id = @updated_by_id, updated_at = @updated_at, version = @new_version
WHERE id = @id AND org_id = @org_id AND version = @version AND deleted_at IS NULL
RETURNING *;

-- name: ListWarehouseZones :many
SELECT * FROM warehouse_zones
WHERE org_id = @org_id AND deleted_at IS NULL
ORDER BY created_at DESC
LIMIT @lmt OFFSET @off;

-- name: CountWarehouseZones :one
SELECT COUNT(*) FROM warehouse_zones WHERE org_id = @org_id AND deleted_at IS NULL;
