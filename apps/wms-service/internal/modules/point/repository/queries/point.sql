-- name: GetPointByID :one
SELECT * FROM points WHERE id = @id AND org_id = @org_id AND deleted_at IS NULL;

-- name: InsertPoint :one
INSERT INTO points (id, org_id, name, code, latitude, longitude, address, remark, created_by_id, updated_by_id)
VALUES (@id, @org_id, @name, @code, @latitude, @longitude, @address, @remark, @created_by_id, @updated_by_id)
RETURNING *;

-- name: UpdatePoint :one
-- Optimistic-lock CAS: version + 1 is DB-computed; deleted_at param enables soft-delete via the same query.
UPDATE points
SET name          = @name,
    latitude      = @latitude,
    longitude     = @longitude,
    address       = @address,
    remark        = @remark,
    updated_by_id = @updated_by_id,
    updated_at    = @updated_at,
    deleted_at    = @deleted_at,
    version       = version + 1
WHERE id = @id AND org_id = @org_id AND version = @version
RETURNING *;

-- name: ListPoints :many
SELECT * FROM points WHERE org_id = @org_id AND deleted_at IS NULL ORDER BY created_at DESC LIMIT @lmt OFFSET @off;

-- name: CountPoints :one
SELECT COUNT(*) FROM points WHERE org_id = @org_id AND deleted_at IS NULL;
