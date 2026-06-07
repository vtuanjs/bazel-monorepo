-- name: GetConfigKeyByName :one
SELECT
    id,
    name,
    description,
    value_type
FROM config_keys
WHERE name = $1
  AND deleted_at IS NULL
LIMIT 1;

-- name: GetConfigKeyByID :one
SELECT
    id,
    name,
    description,
    value_type
FROM config_keys
WHERE id = $1
  AND deleted_at IS NULL
LIMIT 1;

-- name: UpsertOrgConfig :one
INSERT INTO org_configs (org_id, key_id, value, created_by_id)
VALUES ($1, $2, $3, $4)
ON CONFLICT (org_id, key_id) DO UPDATE
SET value        = EXCLUDED.value,
    updated_at   = now(),
    updated_by_id = $4,
    version      = org_configs.version + 1
WHERE org_configs.deleted_at IS NULL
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

-- name: SoftDeleteOrgConfig :one
UPDATE org_configs
SET deleted_at    = now(),
    updated_at    = now(),
    updated_by_id = $3
WHERE org_id = $1
  AND key_id = (SELECT id FROM config_keys WHERE name = $2 AND deleted_at IS NULL)
  AND deleted_at IS NULL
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
WHERE oc.org_id = $1
  AND oc.deleted_at IS NULL
ORDER BY oc.created_at DESC
LIMIT $2 OFFSET $3;

-- name: CountOrgConfigs :one
SELECT COUNT(*)
FROM org_configs
WHERE org_id = $1
  AND deleted_at IS NULL;
