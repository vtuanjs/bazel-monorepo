-- name: GetRoleByID :one
SELECT id, name, app_id, description, created_at, updated_at, deleted_at, version, created_by_id, updated_by_id
FROM roles
WHERE id = $1
  AND deleted_at IS NULL
LIMIT 1;

-- name: GetRoleByName :one
SELECT id, name, app_id, description, created_at, updated_at, deleted_at, version, created_by_id, updated_by_id
FROM roles
WHERE name = $1
  AND deleted_at IS NULL
LIMIT 1;

-- name: SaveRole :one
INSERT INTO roles (id, name, app_id, description, created_by_id, updated_by_id, deleted_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (id) DO UPDATE
SET name          = EXCLUDED.name,
    app_id        = EXCLUDED.app_id,
    description   = EXCLUDED.description,
    updated_at    = now(),
    updated_by_id = EXCLUDED.updated_by_id,
    version       = roles.version + 1,
    deleted_at    = EXCLUDED.deleted_at
RETURNING
    id,
    name,
    app_id,
    description,
    created_at,
    updated_at,
    deleted_at,
    version,
    created_by_id,
    updated_by_id;

-- name: UpdateRole :one
-- Optimistic-lock compare-and-swap: only updates when the caller's expected
-- version still matches. A version mismatch updates zero rows (sqlc returns
-- nil), which the repo translates into a conflict error to retry.
UPDATE roles
SET name          = $2,
    app_id        = $3,
    description   = $4,
    updated_at    = now(),
    updated_by_id = $5,
    deleted_at    = $6,
    version       = version + 1
WHERE id = $1
  AND version = $7
RETURNING
    id,
    name,
    app_id,
    description,
    created_at,
    updated_at,
    deleted_at,
    version,
    created_by_id,
    updated_by_id;

-- name: ListRoles :many
SELECT id, name, app_id, description, created_at, updated_at, deleted_at, version, created_by_id, updated_by_id
FROM roles
WHERE deleted_at IS NULL
ORDER BY name;
