-- All inserts are batch: one statement per catalog. The loader marshals the
-- whole slice to a single JSONB array (@rows) and jsonb_to_recordset expands it
-- into rows server-side — one round-trip, not one Exec per row. JSON null maps
-- to SQL NULL, and nested JSON stays JSONB, so nullable/JSONB columns need no
-- special array typing.

-- name: InsertConfigKeys :exec
-- Upsert config keys. On conflict only the safe display fields (name,
-- description) are synced; the IS DISTINCT FROM guard makes an unchanged row a
-- no-op so re-running does not churn updated_at/version. Same contract on every
-- upsert below.
INSERT INTO config_keys (id, name, description)
SELECT id, name, description
FROM jsonb_to_recordset(@rows::jsonb) AS x(id text, name text, description text)
ON CONFLICT (id) DO UPDATE
SET name        = EXCLUDED.name,
    description = EXCLUDED.description,
    updated_at  = now(),
    version     = config_keys.version + 1
WHERE config_keys.name IS DISTINCT FROM EXCLUDED.name
   OR config_keys.description IS DISTINCT FROM EXCLUDED.description;

-- name: InsertOrgConfigs :exec
-- Per-org values. Insert-only: an existing value is owned by the API/UI.
INSERT INTO org_configs (org_id, key_id, value)
SELECT org_id, key_id, value
FROM jsonb_to_recordset(@rows::jsonb) AS x(org_id text, key_id text, value text)
ON CONFLICT (org_id, key_id) DO NOTHING;

-- name: InsertFeatureFlags :exec
-- enabled/inverse are seeded on create but never updated.
INSERT INTO feature_flags (id, name, description, enabled, inverse)
SELECT id, name, description, enabled, inverse
FROM jsonb_to_recordset(@rows::jsonb) AS x(id text, name text, description text, enabled boolean, inverse boolean)
ON CONFLICT (id) DO UPDATE
SET name        = EXCLUDED.name,
    description = EXCLUDED.description,
    updated_at  = now(),
    version     = feature_flags.version + 1
WHERE feature_flags.name IS DISTINCT FROM EXCLUDED.name
   OR feature_flags.description IS DISTINCT FROM EXCLUDED.description;

-- name: InsertFeatureFlagOrgs :exec
INSERT INTO feature_flag_orgs (feature_flag_id, org_id)
SELECT feature_flag_id, org_id
FROM jsonb_to_recordset(@rows::jsonb) AS x(feature_flag_id text, org_id text)
ON CONFLICT (feature_flag_id, org_id) DO NOTHING;

-- name: InsertRoles :exec
-- "group" is seeded on create but never updated.
INSERT INTO roles (id, name, "group", description)
SELECT id, name, "group", description
FROM jsonb_to_recordset(@rows::jsonb) AS x(id text, name text, "group" text, description text)
ON CONFLICT (id) DO UPDATE
SET name        = EXCLUDED.name,
    description = EXCLUDED.description,
    updated_at  = now(),
    version     = roles.version + 1
WHERE roles.name IS DISTINCT FROM EXCLUDED.name
   OR roles.description IS DISTINCT FROM EXCLUDED.description;

-- name: InsertRuleLabels :exec
-- key/result_strategy/default_output are seeded on create but never updated.
INSERT INTO rule_labels (id, key, name, description, result_strategy, default_output)
SELECT id, key, name, description, result_strategy, default_output
FROM jsonb_to_recordset(@rows::jsonb) AS x(id text, key text, name text, description text, result_strategy text, default_output jsonb)
ON CONFLICT (id) DO UPDATE
SET name        = EXCLUDED.name,
    description = EXCLUDED.description,
    updated_at  = now(),
    version     = rule_labels.version + 1
WHERE rule_labels.name IS DISTINCT FROM EXCLUDED.name
   OR rule_labels.description IS DISTINCT FROM EXCLUDED.description;

-- name: InsertRuleLabelFields :exec
-- Insert-only (no name/description to sync). label_id is set by the loader from
-- the enclosing label.
INSERT INTO rule_label_fields (id, label_id, key, field_type, options, sort_order)
SELECT id, label_id, key, field_type, options, sort_order
FROM jsonb_to_recordset(@rows::jsonb) AS x(id text, label_id text, key text, field_type text, options jsonb, sort_order integer)
ON CONFLICT (id) DO NOTHING;

-- name: InsertRules :exec
-- Rule instances under a label. label_id is set by the loader from the
-- enclosing label; org_id is the resolved org (NULL for a global rule). Only
-- description is synced on re-run; condition/output/priority/enabled/clauses
-- are seeded once and then owned by the API/UI.
INSERT INTO rules (id, label_id, org_id, priority, condition_expr, output_expr, enabled, description, clauses_json)
SELECT id, label_id, org_id, priority, condition_expr, output_expr, enabled, description, clauses_json
FROM jsonb_to_recordset(@rows::jsonb) AS x(
    id text, label_id text, org_id text, priority integer,
    condition_expr text, output_expr text, enabled boolean,
    description text, clauses_json jsonb
)
ON CONFLICT (id) DO UPDATE
SET description = EXCLUDED.description,
    updated_at  = now(),
    version     = rules.version + 1
WHERE rules.description IS DISTINCT FROM EXCLUDED.description;

-- name: GetOrgIDsByCodes :many
-- Resolves many org codes in one round-trip; codes absent from the result are
-- treated as "not found" by the loader and skipped.
SELECT code, id FROM organizations
WHERE code = ANY(@codes::text[])
  AND deleted_at IS NULL;
