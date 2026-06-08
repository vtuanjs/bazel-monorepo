-- name: InsertOrgRole :one
INSERT INTO org_roles (
    id, created_by_id, name, is_system, org_id, description
) VALUES (
    uuid_generate_v7(), $1, $2, false, $3, $4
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
    is_system,
    org_id,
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
    is_system,
    org_id,
    description
FROM org_roles
WHERE id = $1
  AND org_id = $2
  AND deleted_at IS NULL
LIMIT 1;

-- name: UpdateOrgRole :one
UPDATE org_roles
SET
    name          = $3,
    description   = $4,
    updated_at    = now(),
    updated_by_id = $5,
    version       = version + 1
WHERE id = $1
  AND org_id = $2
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
    is_system,
    org_id,
    description;

-- name: SoftDeleteOrgRole :one
UPDATE org_roles
SET
    deleted_at    = now(),
    updated_at    = now(),
    updated_by_id = $3
WHERE id = $1
  AND org_id = $2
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
    is_system,
    org_id,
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
    is_system,
    org_id,
    description
FROM org_roles
WHERE org_id = $1
  AND deleted_at IS NULL
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CountOrgRoles :one
SELECT COUNT(*) FROM org_roles WHERE org_id = $1 AND deleted_at IS NULL;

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
    is_system,
    org_id,
    description
FROM org_roles
WHERE id = $1
  AND org_id = $2
  AND deleted_at IS NULL
LIMIT 1;
