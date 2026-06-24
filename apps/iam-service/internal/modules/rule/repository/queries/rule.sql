-- name: GetRuleLabelByID :one
SELECT id, key, name, description, result_strategy, default_output, created_at, updated_at, deleted_at, version, created_by_id, updated_by_id
FROM rule_labels
WHERE id = $1
  AND deleted_at IS NULL
LIMIT 1;

-- name: GetRuleLabelByKey :one
SELECT id, key, name, description, result_strategy, default_output, created_at, updated_at, deleted_at, version, created_by_id, updated_by_id
FROM rule_labels
WHERE key = $1
  AND deleted_at IS NULL
LIMIT 1;

-- name: ListRuleLabels :many
SELECT id, key, name, description, result_strategy, default_output, created_at, updated_at, deleted_at, version, created_by_id, updated_by_id
FROM rule_labels
WHERE deleted_at IS NULL
ORDER BY key;

-- name: SaveRuleLabel :one
INSERT INTO rule_labels (id, key, name, description, result_strategy, default_output, created_by_id, updated_by_id, deleted_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
ON CONFLICT (id) DO UPDATE
SET key             = EXCLUDED.key,
    name            = EXCLUDED.name,
    description     = EXCLUDED.description,
    result_strategy = EXCLUDED.result_strategy,
    default_output  = EXCLUDED.default_output,
    updated_at      = now(),
    updated_by_id   = EXCLUDED.updated_by_id,
    version         = rule_labels.version + 1,
    deleted_at      = EXCLUDED.deleted_at
RETURNING
    id, key, name, description, result_strategy, default_output, created_at, updated_at, deleted_at, version, created_by_id, updated_by_id;

-- name: UpdateRuleLabel :one
-- Optimistic-lock compare-and-swap: only updates when the caller's expected
-- version still matches. A version mismatch updates zero rows (sqlc returns
-- raw ErrNoRows for non-SELECT :one), which the repo maps to a conflict error.
UPDATE rule_labels
SET name            = $2,
    description     = $3,
    result_strategy = $4,
    default_output  = $5,
    updated_at      = now(),
    updated_by_id   = $6,
    deleted_at      = $7,
    version         = version + 1
WHERE id = $1
  AND version = $8
RETURNING
    id, key, name, description, result_strategy, default_output, created_at, updated_at, deleted_at, version, created_by_id, updated_by_id;

-- name: GetRuleByID :one
SELECT id, label_id, name, org_id, priority, condition_expr, output_expr, enabled, description, clauses_json, created_at, updated_at, deleted_at, version, created_by_id, updated_by_id
FROM rules
WHERE id = $1
  AND deleted_at IS NULL
LIMIT 1;

-- name: ListRulesByLabel :many
SELECT r.id, r.label_id, r.name, r.org_id, r.priority, r.condition_expr, r.output_expr, r.enabled, r.description, r.clauses_json, r.created_at, r.updated_at, r.deleted_at, r.version, r.created_by_id, r.updated_by_id,
       COALESCE(o.name, '') AS org_name
FROM rules r
LEFT JOIN organizations o ON o.id = r.org_id AND o.deleted_at IS NULL
WHERE r.label_id = $1
  AND r.deleted_at IS NULL
ORDER BY r.priority, r.id;

-- name: ListRulesForEval :many
-- Loads enabled rules for a label key applicable to the calling org: global
-- rules (org_id IS NULL) plus rules owned by @org_id, in priority order.
SELECT r.id, r.label_id, r.name, r.org_id, r.priority, r.condition_expr, r.output_expr, r.enabled, r.description, r.clauses_json, r.created_at, r.updated_at, r.deleted_at, r.version, r.created_by_id, r.updated_by_id
FROM rules r
JOIN rule_labels l ON l.id = r.label_id AND l.deleted_at IS NULL
WHERE l.key = $1
  AND r.deleted_at IS NULL
  AND r.enabled = TRUE
  AND (r.org_id IS NULL OR r.org_id = @org_id)
ORDER BY r.priority, r.id;

-- name: SaveRule :one
INSERT INTO rules (id, label_id, name, org_id, priority, condition_expr, output_expr, enabled, description, clauses_json, created_by_id, updated_by_id, deleted_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
ON CONFLICT (id) DO UPDATE
SET name           = EXCLUDED.name,
    org_id         = EXCLUDED.org_id,
    priority       = EXCLUDED.priority,
    condition_expr = EXCLUDED.condition_expr,
    output_expr    = EXCLUDED.output_expr,
    enabled        = EXCLUDED.enabled,
    description    = EXCLUDED.description,
    clauses_json   = EXCLUDED.clauses_json,
    updated_at     = now(),
    updated_by_id  = EXCLUDED.updated_by_id,
    version        = rules.version + 1,
    deleted_at     = EXCLUDED.deleted_at
RETURNING
    id, label_id, name, org_id, priority, condition_expr, output_expr, enabled, description, clauses_json, created_at, updated_at, deleted_at, version, created_by_id, updated_by_id;

-- name: UpdateRule :one
-- Optimistic-lock compare-and-swap (see UpdateRuleLabel). name is immutable —
-- set once on insert and never updated — so it is absent from the SET list.
UPDATE rules
SET org_id         = $2,
    priority       = $3,
    condition_expr = $4,
    output_expr    = $5,
    enabled        = $6,
    description    = $7,
    clauses_json   = $8,
    updated_at     = now(),
    updated_by_id  = $9,
    deleted_at     = $10,
    version        = version + 1
WHERE id = $1
  AND version = $11
RETURNING
    id, label_id, name, org_id, priority, condition_expr, output_expr, enabled, description, clauses_json, created_at, updated_at, deleted_at, version, created_by_id, updated_by_id;
