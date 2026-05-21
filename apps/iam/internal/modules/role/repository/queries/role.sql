-- name: InsertRole :exec
INSERT INTO roles (id, name, description) VALUES ($1, $2, $3);

-- name: GetRoleByID :one
SELECT id, name, description, created_at, updated_at, organization_id
FROM roles
WHERE id = $1
LIMIT 1;

-- name: GetRoleByName :one
SELECT id, name, description, created_at, updated_at, organization_id
FROM roles
WHERE name = $1
LIMIT 1;

-- name: UpdateRole :exec
UPDATE roles SET name = $2, description = $3, updated_at = NOW() WHERE id = $1;

-- name: DeleteRole :exec
DELETE FROM roles WHERE id = $1;

-- name: ListRoles :many
SELECT id, name, description, created_at, updated_at, organization_id
FROM roles
ORDER BY name;

-- name: GetPermissionsByRoleID :many
SELECT p.id, p.action
FROM permissions p
JOIN role_permissions rp ON rp.permission_id = p.id
WHERE rp.role_id = $1;
