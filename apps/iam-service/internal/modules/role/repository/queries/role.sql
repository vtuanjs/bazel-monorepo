-- name: InsertRole :exec
INSERT INTO roles (id, name, "group", description) VALUES ($1, $2, $3, $4);

-- name: GetRoleByID :one
SELECT id, name, "group", description, created_at, updated_at
FROM roles
WHERE id = $1
  AND deleted_at IS NULL
LIMIT 1;

-- name: GetRoleByName :one
SELECT id, name, "group", description, created_at, updated_at
FROM roles
WHERE name = $1
  AND deleted_at IS NULL
LIMIT 1;

-- name: UpdateRole :exec
UPDATE roles SET name = $2, description = $3, updated_at = NOW() WHERE id = $1 AND deleted_at IS NULL;

-- name: DeleteRole :exec
UPDATE roles SET deleted_at = NOW(), updated_at = NOW() WHERE id = $1 AND deleted_at IS NULL;

-- name: ListRoles :many
SELECT id, name, "group", description, created_at, updated_at
FROM roles
WHERE deleted_at IS NULL
ORDER BY name;
