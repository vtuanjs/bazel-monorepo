-- name: InsertOrganization :one
INSERT INTO organizations (
    id, created_by_id, code, name, logo_url, locked, metadata, address, owner_id
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9
)
RETURNING
    id,
    created_at,
    updated_at,
    deleted_at,
    version,
    created_by_id,
    updated_by_id,
    code,
    name,
    logo_url,
    locked,
    metadata,
    address,
    owner_id;

-- name: GetOrganizationByID :one
SELECT
    id,
    created_at,
    updated_at,
    deleted_at,
    version,
    created_by_id,
    updated_by_id,
    code,
    name,
    logo_url,
    locked,
    metadata,
    address,
    owner_id
FROM organizations
WHERE id = $1
  AND deleted_at IS NULL
LIMIT 1;

-- name: UpdateOrganization :one
UPDATE organizations
SET
    name         = $2,
    logo_url     = $3,
    address      = $4,
    metadata     = $5,
    updated_at   = now(),
    updated_by_id = $6,
    version      = version + 1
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
    code,
    name,
    logo_url,
    locked,
    metadata,
    address,
    owner_id;

-- name: SoftDeleteOrganization :one
UPDATE organizations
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
    code,
    name,
    logo_url,
    locked,
    metadata,
    address,
    owner_id;

-- name: ListOrganizations :many
SELECT
    id,
    created_at,
    updated_at,
    deleted_at,
    version,
    created_by_id,
    updated_by_id,
    code,
    name,
    logo_url,
    locked,
    metadata,
    address,
    owner_id
FROM organizations
WHERE deleted_at IS NULL
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountOrganizations :one
SELECT COUNT(*) FROM organizations WHERE deleted_at IS NULL;

-- name: GetOrganizationByIDForWrite :one
SELECT
    id,
    created_at,
    updated_at,
    deleted_at,
    version,
    created_by_id,
    updated_by_id,
    code,
    name,
    logo_url,
    locked,
    metadata,
    address,
    owner_id
FROM organizations
WHERE id = $1
  AND deleted_at IS NULL
LIMIT 1;
