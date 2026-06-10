-- name: GetOrgRoleByID :one
SELECT
    id,
    created_at,
    updated_at,
    deleted_at,
    version,
    created_by_id,
    updated_by_id,
    name,
    "group",
    description
FROM roles
WHERE id = $1
  AND deleted_at IS NULL
LIMIT 1;

-- name: GetOrgRoleByIDForCmd :one
SELECT
    id,
    created_at,
    updated_at,
    deleted_at,
    version,
    created_by_id,
    updated_by_id,
    name,
    "group",
    description
FROM roles
WHERE id = $1
LIMIT 1;

-- name: SaveOrgRole :one
INSERT INTO roles (id, name, "group", description, created_by_id, updated_by_id, deleted_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (id) DO UPDATE
SET name          = EXCLUDED.name,
    description   = EXCLUDED.description,
    updated_at    = now(),
    updated_by_id = EXCLUDED.updated_by_id,
    version       = roles.version + 1,
    deleted_at    = EXCLUDED.deleted_at
RETURNING
    id,
    created_at,
    updated_at,
    deleted_at,
    version,
    created_by_id,
    updated_by_id,
    name,
    "group",
    description;

-- name: ListOrgRoles :many
SELECT
    id,
    created_at,
    updated_at,
    deleted_at,
    version,
    created_by_id,
    updated_by_id,
    name,
    "group",
    description
FROM roles
WHERE deleted_at IS NULL
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountOrgRoles :one
SELECT COUNT(*) FROM roles WHERE deleted_at IS NULL;
