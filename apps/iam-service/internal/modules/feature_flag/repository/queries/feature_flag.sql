-- name: GetFeatureFlagByID :one
SELECT
    id,
    created_at,
    updated_at,
    deleted_at,
    version,
    created_by_id,
    updated_by_id,
    name,
    description,
    enabled,
    org_percentage
FROM feature_flags
WHERE id = $1
  AND deleted_at IS NULL
LIMIT 1;

-- name: GetFeatureFlagByIDForCmd :one
SELECT
    id,
    created_at,
    updated_at,
    deleted_at,
    version,
    created_by_id,
    updated_by_id,
    name,
    description,
    enabled,
    org_percentage
FROM feature_flags
WHERE id = $1
LIMIT 1;

-- name: GetFeatureFlagByName :one
SELECT
    id,
    created_at,
    updated_at,
    deleted_at,
    version,
    created_by_id,
    updated_by_id,
    name,
    description,
    enabled,
    org_percentage
FROM feature_flags
WHERE name = $1
  AND deleted_at IS NULL
LIMIT 1;

-- name: SaveFeatureFlag :one
INSERT INTO feature_flags (id, name, description, enabled, org_percentage, created_by_id, updated_by_id, deleted_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (id) DO UPDATE
SET description    = EXCLUDED.description,
    enabled        = EXCLUDED.enabled,
    org_percentage = EXCLUDED.org_percentage,
    updated_at     = now(),
    updated_by_id  = EXCLUDED.updated_by_id,
    version        = feature_flags.version + 1,
    deleted_at     = EXCLUDED.deleted_at
RETURNING
    id,
    created_at,
    updated_at,
    deleted_at,
    version,
    created_by_id,
    updated_by_id,
    name,
    description,
    enabled,
    org_percentage;

-- name: ListFeatureFlags :many
SELECT
    id,
    created_at,
    updated_at,
    deleted_at,
    version,
    created_by_id,
    updated_by_id,
    name,
    description,
    enabled,
    org_percentage
FROM feature_flags
WHERE deleted_at IS NULL
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountFeatureFlags :one
SELECT COUNT(*) FROM feature_flags WHERE deleted_at IS NULL;

-- name: InsertFeatureFlagOrg :exec
INSERT INTO feature_flag_orgs (feature_flag_id, org_id, created_by_id)
VALUES ($1, $2, $3)
ON CONFLICT DO NOTHING;

-- name: DeleteFeatureFlagOrg :exec
DELETE FROM feature_flag_orgs
WHERE feature_flag_id = $1
  AND org_id = $2;

-- name: ListOrgsByFlagID :many
SELECT org_id FROM feature_flag_orgs WHERE feature_flag_id = $1;

-- name: ExistsFeatureFlagOrg :one
SELECT EXISTS(
    SELECT 1 FROM feature_flag_orgs
    WHERE feature_flag_id = $1
      AND org_id = $2
);
