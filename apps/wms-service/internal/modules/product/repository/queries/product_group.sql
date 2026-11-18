-- name: GetProductGroupByID :one
SELECT * FROM product_groups WHERE id = @id AND org_id = @org_id AND deleted_at IS NULL;

-- name: InsertProductGroup :one
INSERT INTO product_groups (id, org_id, name, code, remark, created_by_id, updated_by_id)
VALUES (@id, @org_id, @name, @code, @remark, @created_by_id, @updated_by_id)
RETURNING *;

-- name: UpdateProductGroup :one
UPDATE product_groups
SET name = @name, remark = @remark, updated_by_id = @updated_by_id, updated_at = @updated_at, version = @new_version
WHERE id = @id AND org_id = @org_id AND version = @version AND deleted_at IS NULL
RETURNING *;

-- name: DeleteProductGroup :one
UPDATE product_groups
SET deleted_at = @deleted_at, updated_by_id = @updated_by_id, updated_at = @updated_at, version = @new_version
WHERE id = @id AND org_id = @org_id AND version = @version AND deleted_at IS NULL
RETURNING *;

-- name: ListProductGroups :many
SELECT * FROM product_groups
WHERE org_id = @org_id AND deleted_at IS NULL
ORDER BY created_at DESC
LIMIT @lmt OFFSET @off;

-- name: CountProductGroups :one
SELECT COUNT(*) FROM product_groups WHERE org_id = @org_id AND deleted_at IS NULL;
