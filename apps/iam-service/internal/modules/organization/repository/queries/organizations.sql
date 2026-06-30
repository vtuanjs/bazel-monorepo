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
    owner_id,
    apps
FROM organizations
WHERE id = $1
  AND deleted_at IS NULL
LIMIT 1;

-- name: SaveOrganization :one
INSERT INTO organizations (id, code, name, logo_url, locked, metadata, address, owner_id, apps, created_by_id, updated_by_id, deleted_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
ON CONFLICT (id) DO UPDATE
SET name          = EXCLUDED.name,
    logo_url      = EXCLUDED.logo_url,
    address       = EXCLUDED.address,
    metadata      = EXCLUDED.metadata,
    locked        = EXCLUDED.locked,
    apps          = EXCLUDED.apps,
    updated_at    = now(),
    updated_by_id = EXCLUDED.updated_by_id,
    version       = organizations.version + 1,
    deleted_at    = EXCLUDED.deleted_at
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
    owner_id,
    apps;

-- name: UpdateOrganization :one
-- Optimistic-lock compare-and-swap: only updates when the caller's expected
-- version still matches. A version mismatch updates zero rows (raw ErrNoRows),
-- which the repo translates into a conflict error to retry.
UPDATE organizations
SET code          = $2,
    name          = $3,
    logo_url      = $4,
    locked        = $5,
    metadata      = $6,
    address       = $7,
    owner_id      = $8,
    apps          = $9,
    updated_at    = now(),
    updated_by_id = $10,
    deleted_at    = $11,
    version       = version + 1
WHERE id = $1
  AND version = $12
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
    owner_id,
    apps;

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
    owner_id,
    apps
FROM organizations
WHERE deleted_at IS NULL
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountOrganizations :one
SELECT COUNT(*) FROM organizations WHERE deleted_at IS NULL;

-- name: GetOrganizationByCode :one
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
    owner_id,
    apps
FROM organizations
WHERE code = $1
  AND deleted_at IS NULL
LIMIT 1;

-- name: ListOrganizationsByUserID :many
SELECT
    o.id,
    o.created_at,
    o.updated_at,
    o.deleted_at,
    o.version,
    o.created_by_id,
    o.updated_by_id,
    o.code,
    o.name,
    o.logo_url,
    o.locked,
    o.metadata,
    o.address,
    o.owner_id,
    o.apps
FROM organizations o
INNER JOIN org_members m ON m.org_id = o.id
WHERE m.user_id = $1
  AND m.deleted_at IS NULL
  AND m.disabled = false
  AND o.deleted_at IS NULL
ORDER BY o.created_at DESC;
