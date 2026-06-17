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
    inverse
FROM feature_flags
WHERE id = $1
  AND deleted_at IS NULL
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
    inverse
FROM feature_flags
WHERE name = $1
  AND deleted_at IS NULL
LIMIT 1;

-- name: UpdateFeatureFlag :one
-- Optimistic-lock compare-and-swap: only updates when the caller's expected
-- version still matches. A version mismatch updates zero rows (raw ErrNoRows),
-- which the repo translates into a conflict error to retry.
UPDATE feature_flags
SET description   = $2,
    enabled       = $3,
    inverse       = $4,
    updated_at    = now(),
    updated_by_id = $5,
    version       = version + 1
WHERE id = $1
  AND version = $6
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
    inverse;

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
    inverse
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

-- name: ListOrgsForFeatureFlag :many
-- Paginated list of organizations for the flag-admin picker. `selected` marks
-- orgs already linked to the given feature flag in feature_flag_orgs.
SELECT
    o.id,
    o.name,
    (ffo.org_id IS NOT NULL)::boolean AS selected
FROM organizations o
LEFT JOIN feature_flag_orgs ffo
       ON ffo.org_id = o.id
      AND ffo.feature_flag_id = $1
WHERE o.deleted_at IS NULL
ORDER BY o.name
LIMIT $2 OFFSET $3;

-- name: CountOrgs :one
SELECT COUNT(*) FROM organizations WHERE deleted_at IS NULL;

-- name: GetOrgsForFlag :many
SELECT o.id, o.name
FROM organizations o
INNER JOIN feature_flag_orgs ffo ON ffo.org_id = o.id AND ffo.feature_flag_id = $1
WHERE o.deleted_at IS NULL
ORDER BY o.name;
