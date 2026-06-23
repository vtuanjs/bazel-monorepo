-- name: GetRuleLabelFieldByID :one
SELECT id, label_id, key, name, field_type, options, required, sort_order, created_at, updated_at, deleted_at, version, created_by_id, updated_by_id
FROM rule_label_fields
WHERE id = $1
  AND deleted_at IS NULL
LIMIT 1;

-- name: ListRuleLabelFields :many
SELECT id, label_id, key, name, field_type, options, required, sort_order, created_at, updated_at, deleted_at, version, created_by_id, updated_by_id
FROM rule_label_fields
WHERE label_id = $1
  AND deleted_at IS NULL
ORDER BY sort_order, key;

-- name: SaveRuleLabelField :one
INSERT INTO rule_label_fields (id, label_id, key, name, field_type, options, required, sort_order, created_by_id, updated_by_id, deleted_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
ON CONFLICT (id) DO UPDATE
SET name          = EXCLUDED.name,
    field_type    = EXCLUDED.field_type,
    options       = EXCLUDED.options,
    required      = EXCLUDED.required,
    sort_order    = EXCLUDED.sort_order,
    updated_at    = now(),
    updated_by_id = EXCLUDED.updated_by_id,
    version       = rule_label_fields.version + 1,
    deleted_at    = EXCLUDED.deleted_at
RETURNING
    id, label_id, key, name, field_type, options, required, sort_order, created_at, updated_at, deleted_at, version, created_by_id, updated_by_id;

-- name: UpdateRuleLabelField :one
-- Optimistic-lock compare-and-swap (see UpdateRuleLabel).
UPDATE rule_label_fields
SET name          = $2,
    field_type    = $3,
    options       = $4,
    required      = $5,
    sort_order    = $6,
    updated_at    = now(),
    updated_by_id = $7,
    deleted_at    = $8,
    version       = version + 1
WHERE id = $1
  AND version = $9
RETURNING
    id, label_id, key, name, field_type, options, required, sort_order, created_at, updated_at, deleted_at, version, created_by_id, updated_by_id;
