-- name: GetConfigKeyByName :one
SELECT
    id,
    name,
    description
FROM config_keys
WHERE name = $1
  AND deleted_at IS NULL
LIMIT 1;

-- name: GetConfigKeyByID :one
SELECT
    id,
    name,
    description
FROM config_keys
WHERE id = $1
  AND deleted_at IS NULL
LIMIT 1;

-- name: GetOrgConfigByID :one
-- Base-table read by PK (no JOIN, so KeyName is not selected). Reused as the
-- load-before-mutate step inside RetryUpdateOrgConfig; its column list matches
-- UpdateOrgConfig's RETURNING so one base-row mapper handles both.
SELECT
    id,
    created_at,
    updated_at,
    deleted_at,
    version,
    created_by_id,
    updated_by_id,
    org_id,
    key_id,
    value
FROM org_configs
WHERE id = $1
  AND deleted_at IS NULL
LIMIT 1;

-- name: UpdateOrgConfig :one
-- Optimistic-lock compare-and-swap: only updates when the caller's expected
-- version still matches. A version mismatch updates zero rows, surfaced by
-- UPDATE ... RETURNING as raw ErrNoRows, which the repo maps into a retryable
-- conflict. RETURNING mirrors GetOrgConfigByID (base columns, no KeyName).
UPDATE org_configs
SET value         = $2,
    updated_at    = now(),
    updated_by_id = $3,
    deleted_at    = $4,
    version       = version + 1
WHERE id = $1
  AND version = $5
RETURNING
    id,
    created_at,
    updated_at,
    deleted_at,
    version,
    created_by_id,
    updated_by_id,
    org_id,
    key_id,
    value;

-- name: SaveOrgConfig :one
INSERT INTO org_configs (org_id, key_id, value, created_by_id, updated_by_id, deleted_at)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (org_id, key_id) DO UPDATE
SET value         = EXCLUDED.value,
    updated_at    = now(),
    updated_by_id = EXCLUDED.updated_by_id,
    version       = org_configs.version + 1,
    deleted_at    = EXCLUDED.deleted_at
RETURNING
    id,
    created_at,
    updated_at,
    deleted_at,
    version,
    created_by_id,
    updated_by_id,
    org_id,
    key_id,
    value;

-- name: GetOrgConfigByKeyID :one
SELECT
    oc.id,
    oc.created_at,
    oc.updated_at,
    oc.deleted_at,
    oc.version,
    oc.created_by_id,
    oc.updated_by_id,
    oc.org_id,
    oc.key_id,
    oc.value,
    ck.name AS key_name
FROM org_configs oc
JOIN config_keys ck ON ck.id = oc.key_id
WHERE oc.org_id = $1
  AND oc.key_id = $2
  AND oc.deleted_at IS NULL
LIMIT 1;

-- name: GetOrgConfigByKeyName :one
SELECT
    oc.id,
    oc.created_at,
    oc.updated_at,
    oc.deleted_at,
    oc.version,
    oc.created_by_id,
    oc.updated_by_id,
    oc.org_id,
    oc.key_id,
    oc.value,
    ck.name AS key_name
FROM org_configs oc
JOIN config_keys ck ON ck.id = oc.key_id
WHERE oc.org_id = $1
  AND ck.name = $2
  AND oc.deleted_at IS NULL
LIMIT 1;

-- name: ListOrgConfigs :many
SELECT
    oc.id,
    oc.created_at,
    oc.updated_at,
    oc.deleted_at,
    oc.version,
    oc.created_by_id,
    oc.updated_by_id,
    oc.org_id,
    oc.key_id,
    oc.value,
    ck.name AS key_name
FROM org_configs oc
JOIN config_keys ck ON ck.id = oc.key_id
WHERE 1 = 1
  AND oc.org_id = @org_id -- :if @org_id
  AND oc.key_id = @key_id -- :if @key_id
  AND oc.deleted_at IS NULL
ORDER BY oc.created_at DESC
LIMIT @lmt OFFSET @off;

-- name: CountOrgConfigs :one
SELECT COUNT(*)
FROM org_configs oc
JOIN config_keys ck ON ck.id = oc.key_id
WHERE 1 = 1
  AND oc.org_id = @org_id -- :if @org_id
  AND oc.key_id = @key_id -- :if @key_id
  AND oc.deleted_at IS NULL;

-- name: ListAllOrgConfigs :many
SELECT
    oc.org_id,
    ck.name AS key_name,
    oc.value
FROM org_configs oc
JOIN config_keys ck ON ck.id = oc.key_id
WHERE oc.deleted_at IS NULL
ORDER BY oc.org_id ASC, ck.name ASC
LIMIT $1 OFFSET $2;

-- name: CountAllOrgConfigs :one
SELECT COUNT(*)
FROM org_configs
WHERE deleted_at IS NULL;

-- name: ListConfigKeys :many
SELECT
    ck.id,
    ck.name,
    ck.description,
    COUNT(oc.id)::int AS total_org_configs
FROM config_keys ck
LEFT JOIN org_configs oc ON oc.key_id = ck.id AND oc.deleted_at IS NULL
WHERE ck.deleted_at IS NULL
GROUP BY ck.id
ORDER BY ck.name ASC
LIMIT $1 OFFSET $2;

-- name: CountConfigKeys :one
SELECT COUNT(*)
FROM config_keys
WHERE deleted_at IS NULL;

-- name: GetConfigKeyByNameWithCount :one
SELECT
    ck.id,
    ck.name,
    ck.description,
    COUNT(oc.id)::int AS total_org_configs
FROM config_keys ck
LEFT JOIN org_configs oc ON oc.key_id = ck.id AND oc.deleted_at IS NULL
WHERE ck.name = $1
  AND ck.deleted_at IS NULL
GROUP BY ck.id
LIMIT 1;

-- name: GetConfigKeyByIDWithCount :one
SELECT
    ck.id,
    ck.name,
    ck.description,
    COUNT(oc.id)::int AS total_org_configs
FROM config_keys ck
LEFT JOIN org_configs oc ON oc.key_id = ck.id AND oc.deleted_at IS NULL
WHERE ck.id = $1
  AND ck.deleted_at IS NULL
GROUP BY ck.id
LIMIT 1;
