-- name: GetCheckingByID :one
SELECT * FROM checkings WHERE id = @id AND org_id = @org_id AND deleted_at IS NULL;

-- name: InsertChecking :one
INSERT INTO checkings (id, org_id, code, status, vehicle_plate, driver_name, driver_phone, driver_id_no, scheduled_at, remark, created_by_id, updated_by_id)
VALUES (@id, @org_id, @code, @status, @vehicle_plate, @driver_name, @driver_phone, @driver_id_no, @scheduled_at, @remark, @created_by_id, @updated_by_id)
RETURNING *;

-- name: UpdateChecking :one
UPDATE checkings
SET status = @status, vehicle_plate = @vehicle_plate, driver_name = @driver_name, driver_phone = @driver_phone, driver_id_no = @driver_id_no, scheduled_at = @scheduled_at, checked_at = @checked_at, remark = @remark, updated_by_id = @updated_by_id, updated_at = @updated_at, version = @new_version
WHERE id = @id AND org_id = @org_id AND version = @version AND deleted_at IS NULL
RETURNING *;

-- name: DeleteChecking :one
UPDATE checkings
SET deleted_at = @deleted_at, updated_by_id = @updated_by_id, updated_at = @updated_at, version = @new_version
WHERE id = @id AND org_id = @org_id AND version = @version AND deleted_at IS NULL
RETURNING *;

-- name: ListCheckings :many
SELECT * FROM checkings
WHERE org_id = @org_id AND deleted_at IS NULL
ORDER BY created_at DESC
LIMIT @lmt OFFSET @off;

-- name: CountCheckings :one
SELECT COUNT(*) FROM checkings WHERE org_id = @org_id AND deleted_at IS NULL;
