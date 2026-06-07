-- name: InsertRole :exec
INSERT INTO internal_roles (id, name, description) VALUES ($1, $2, $3);

-- name: GetRoleByID :one
SELECT id, name, description, created_at, updated_at
FROM internal_roles
WHERE id = $1
  AND deleted_at IS NULL
LIMIT 1;

-- name: GetRoleByName :one
SELECT id, name, description, created_at, updated_at
FROM internal_roles
WHERE name = $1
  AND deleted_at IS NULL
LIMIT 1;

-- name: UpdateRole :exec
UPDATE internal_roles SET name = $2, description = $3, updated_at = NOW() WHERE id = $1 AND deleted_at IS NULL;

-- name: DeleteRole :exec
UPDATE internal_roles SET deleted_at = NOW(), updated_at = NOW() WHERE id = $1 AND deleted_at IS NULL;

-- name: ListRoles :many
SELECT id, name, description, created_at, updated_at
FROM internal_roles
WHERE deleted_at IS NULL
ORDER BY name;

-- name: GetPermissionsByRoleID :many
SELECT p.display_order AS id, p.name AS action
FROM internal_permissions p
JOIN internal_roles_on_permissions rp ON rp.permission_id = p.id
WHERE rp.role_id = $1;
