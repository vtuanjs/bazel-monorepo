-- name: InsertOrgRole :one
INSERT INTO roles (
    id, created_by_id, name, "group", description
) VALUES (
    uuid_generate_v7(), $1, $2, $3, $4
)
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

-- name: UpdateOrgRole :one
UPDATE roles
SET
    name          = $2,
    description   = $3,
    updated_at    = now(),
    updated_by_id = $4,
    version       = version + 1
WHERE id = $1
  AND deleted_at IS NULL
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

-- name: SoftDeleteOrgRole :one
UPDATE roles
SET
    deleted_at    = now(),
    updated_at    = now(),
    updated_by_id = $2
WHERE id = $1
  AND deleted_at IS NULL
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

-- name: GetOrgRoleByIDForWrite :one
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
