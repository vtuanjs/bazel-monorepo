-- name: GetLabelByID :one
SELECT * FROM labels WHERE id = @id AND org_id = @org_id AND deleted_at IS NULL;

-- name: InsertLabel :one
INSERT INTO labels (id, org_id, name, code, color, remark, created_by_id, updated_by_id)
VALUES (@id, @org_id, @name, @code, @color, @remark, @created_by_id, @updated_by_id)
RETURNING *;

-- name: UpdateLabel :one
UPDATE labels
SET name = @name, color = @color, remark = @remark, updated_by_id = @updated_by_id, updated_at = @updated_at, version = @new_version
WHERE id = @id AND org_id = @org_id AND version = @version AND deleted_at IS NULL
RETURNING *;

-- name: DeleteLabel :one
UPDATE labels
SET deleted_at = @deleted_at, updated_by_id = @updated_by_id, updated_at = @updated_at, version = @new_version
WHERE id = @id AND org_id = @org_id AND version = @version AND deleted_at IS NULL
RETURNING *;

-- name: ListLabels :many
SELECT * FROM labels
WHERE org_id = @org_id AND deleted_at IS NULL
ORDER BY created_at DESC
LIMIT @lmt OFFSET @off;

-- name: CountLabels :one
SELECT COUNT(*) FROM labels WHERE org_id = @org_id AND deleted_at IS NULL;
