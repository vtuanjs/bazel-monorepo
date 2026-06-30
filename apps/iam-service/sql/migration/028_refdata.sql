-- +goose Up
-- Seed global reference catalogs (apps, roles, config keys, feature flags,
-- rule labels/fields/rules). These rows were previously applied by the
-- `just refdata` post-deploy command. Conflict behavior mirrors the old upsert
-- contract: name/description synced for apps, roles, config_keys,
-- feature_flags, rule_labels, and rules; insert-only (DO NOTHING) for
-- org_configs, feature_flag_orgs, and rule_label_fields.

-- apps
INSERT INTO apps (id, description) VALUES
    ('lms', 'Learning Management System'),
    ('cms', 'Content Management System'),
    ('wms', 'Warehouse Management System'),
    ('oms', 'Order Management System'),
    ('crm', 'Customer Relationship Management'),
    ('tms', 'Transport Management System')
ON CONFLICT (id) DO UPDATE
    SET description = EXCLUDED.description
    WHERE apps.description IS DISTINCT FROM EXCLUDED.description;

-- roles
INSERT INTO roles (id, name, description) VALUES
    ('internal_admin', 'INTERNAL_ADMIN', 'Full administrative access across all organizations.'),
    ('org_admin',      'ORG_ADMIN',      'Administrative access scoped to a single organization.'),
    ('org_member',     'ORG_MEMBER',     'Standard member access within an organization.')
ON CONFLICT (id) DO UPDATE
    SET name        = EXCLUDED.name,
        description = EXCLUDED.description
    WHERE (roles.name, roles.description) IS DISTINCT FROM (EXCLUDED.name, EXCLUDED.description);

-- config_keys
INSERT INTO config_keys (id, name, description) VALUES
    ('max_login_attempts',          'max_login_attempts',          'Maximum failed login attempts before an account is locked.'),
    ('session_idle_timeout_minutes','session_idle_timeout_minutes','Minutes of inactivity before a session is invalidated.')
ON CONFLICT (id) DO UPDATE
    SET name        = EXCLUDED.name,
        description = EXCLUDED.description
    WHERE (config_keys.name, config_keys.description) IS DISTINCT FROM (EXCLUDED.name, EXCLUDED.description);

-- org_configs: insert-only; org_code resolved via subquery, silently skipped if org absent.
INSERT INTO org_configs (org_id, key_id, value)
    SELECT id, 'max_login_attempts', '5'  FROM organizations WHERE code = 'ALPHA'
ON CONFLICT DO NOTHING;

INSERT INTO org_configs (org_id, key_id, value)
    SELECT id, 'max_login_attempts', '10' FROM organizations WHERE code = 'BETA'
ON CONFLICT DO NOTHING;

-- feature_flags
INSERT INTO feature_flags (id, name, description, enabled, inverse) VALUES
    ('new_billing_flow', 'new_billing_flow', 'Route checkout through the redesigned billing pipeline.', false, true),
    ('maintenance_mode', 'maintenance_mode', 'Serve a maintenance banner and reject mutating requests.',  false, true)
ON CONFLICT (id) DO UPDATE
    SET name        = EXCLUDED.name,
        description = EXCLUDED.description
    WHERE (feature_flags.name, feature_flags.description) IS DISTINCT FROM (EXCLUDED.name, EXCLUDED.description);

-- feature_flag_orgs: insert-only; org_code resolved via subquery.
INSERT INTO feature_flag_orgs (feature_flag_id, org_id)
    SELECT 'new_billing_flow', id FROM organizations WHERE code IN ('ALPHA', 'BETA')
ON CONFLICT DO NOTHING;

-- rule_labels (keyed by `key`)
INSERT INTO rule_labels (id, key, name, description, result_strategy, default_output) VALUES
    (
        uuid_generate_v7(),
        'loan_risk',
        'Loan Risk',
        'Risk decision applied to incoming loan applications.',
        'FIRST_MATCH',
        '{"decision": "REVIEW"}'::jsonb
    )
ON CONFLICT (key) DO UPDATE
    SET name        = EXCLUDED.name,
        description = EXCLUDED.description
    WHERE (rule_labels.name, rule_labels.description) IS DISTINCT FROM (EXCLUDED.name, EXCLUDED.description);

-- rule_label_fields: insert-only; parent label resolved via subquery.
INSERT INTO rule_label_fields (id, label_id, key, field_type, options, sort_order)
    SELECT uuid_generate_v7(), id, 'amount',  'NUMBER', NULL, 0
    FROM   rule_labels WHERE key = 'loan_risk'
ON CONFLICT (label_id, key) DO NOTHING;

INSERT INTO rule_label_fields (id, label_id, key, field_type, options, sort_order)
    SELECT uuid_generate_v7(), id, 'country', 'SELECT', '[{"value":"VN"},{"value":"US"},{"value":"SG"}]'::jsonb, 1
    FROM   rule_labels WHERE key = 'loan_risk'
ON CONFLICT (label_id, key) DO NOTHING;

-- rules (partial unique index: label_id, name WHERE deleted_at IS NULL AND name IS NOT NULL)
-- alpha_high_amount: org-scoped; structured condition compiled to CEL.
INSERT INTO rules (id, label_id, org_id, name, priority, condition_expr, output_expr, enabled, description, clauses_json)
    SELECT
        uuid_generate_v7(),
        rl.id,
        o.id,
        'alpha_high_amount',
        10,
        'amount > 1000000',
        '{"decision": "DENY"}',
        true,
        'Deny very large loans for ALPHA.',
        '{"logic":"AND","clauses":[{"field":"amount","op":">","value":1000000}]}'::jsonb
    FROM rule_labels rl, organizations o
    WHERE rl.key = 'loan_risk' AND o.code = 'ALPHA'
ON CONFLICT (label_id, name) WHERE deleted_at IS NULL AND name IS NOT NULL
DO UPDATE SET description = EXCLUDED.description
    WHERE rules.description IS DISTINCT FROM EXCLUDED.description;

-- global_cap: global rule (NULL org_id); raw CEL, no clauses_json.
INSERT INTO rules (id, label_id, org_id, name, priority, condition_expr, output_expr, enabled, description, clauses_json)
    SELECT
        uuid_generate_v7(),
        id,
        NULL,
        'global_cap',
        20,
        'amount > 5000000',
        '{"decision": "DENY"}',
        true,
        'Hard global cap on loan amount.',
        NULL
    FROM rule_labels WHERE key = 'loan_risk'
ON CONFLICT (label_id, name) WHERE deleted_at IS NULL AND name IS NOT NULL
DO UPDATE SET description = EXCLUDED.description
    WHERE rules.description IS DISTINCT FROM EXCLUDED.description;

-- +goose Down
DELETE FROM rules       WHERE name IN ('alpha_high_amount', 'global_cap');
DELETE FROM rule_label_fields WHERE key IN ('amount', 'country') AND label_id IN (SELECT id FROM rule_labels WHERE key = 'loan_risk');
DELETE FROM rule_labels WHERE key = 'loan_risk';
DELETE FROM feature_flag_orgs WHERE feature_flag_id IN ('new_billing_flow');
DELETE FROM feature_flags  WHERE id IN ('new_billing_flow', 'maintenance_mode');
DELETE FROM org_configs    WHERE key_id IN ('max_login_attempts', 'session_idle_timeout_minutes');
DELETE FROM config_keys    WHERE id IN ('max_login_attempts', 'session_idle_timeout_minutes');
DELETE FROM roles WHERE id IN ('internal_admin', 'org_admin', 'org_member');
DELETE FROM apps  WHERE id IN ('lms', 'cms', 'wms', 'oms', 'crm', 'tms');
