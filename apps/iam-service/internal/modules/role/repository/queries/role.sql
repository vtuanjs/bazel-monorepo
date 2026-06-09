-- name: GetRoleByID :one
SELECT id, name, "group", description, created_at, updated_at, deleted_at, version, created_by_id, updated_by_id
FROM roles
WHERE id = $1
  AND deleted_at IS NULL
LIMIT 1;

-- name: GetRoleByIDForWrite :one
SELECT id, name, "group", description, created_at, updated_at, deleted_at, version, created_by_id, updated_by_id
FROM roles
WHERE id = $1
  AND deleted_at IS NULL
LIMIT 1;

-- name: GetRoleByName :one
SELECT id, name, "group", description, created_at, updated_at, deleted_at, version, created_by_id, updated_by_id
FROM roles
WHERE name = $1
  AND deleted_at IS NULL
LIMIT 1;

-- name: SaveRole :one
INSERT INTO roles (id, name, "group", description, created_by_id, updated_by_id, deleted_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (id) DO UPDATE
SET name          = EXCLUDED.name,
    "group"       = EXCLUDED."group",
    description   = EXCLUDED.description,
    updated_at    = now(),
    updated_by_id = EXCLUDED.updated_by_id,
    version       = roles.version + 1,
    deleted_at    = EXCLUDED.deleted_at
WHERE roles.deleted_at IS NULL
RETURNING
    id,
    name,
    "group",
    description,
    created_at,
    updated_at,
    deleted_at,
    version,
    created_by_id,
    updated_by_id;

-- name: ListRoles :many
SELECT id, name, "group", description, created_at, updated_at, deleted_at, version, created_by_id, updated_by_id
FROM roles
WHERE deleted_at IS NULL
ORDER BY name;
