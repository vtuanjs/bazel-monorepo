-- +goose Up

-- ============================================================
-- Users  (password: 123456)
-- ============================================================
INSERT INTO users (email, password, name, role, activated, change_pass_required, created_at)
VALUES
    ('internal.admin@vtuan.js',    crypt('123456', gen_salt('bf', 10)), 'Internal Admin',    'INTERNAL_ADMIN',    true, false, now() + (random() * interval '500 milliseconds')),
    ('internal.viewer@vtuan.js',   crypt('123456', gen_salt('bf', 10)), 'Internal Viewer',   'INTERNAL_VIEWER',   true, false, now() + (random() * interval '500 milliseconds')),
    ('internal.operator@vtuan.js', crypt('123456', gen_salt('bf', 10)), 'Internal Operator', 'INTERNAL_OPERATOR', true, false, now() + (random() * interval '500 milliseconds')),
    ('user@vtuan.js',              crypt('123456', gen_salt('bf', 10)), 'Regular User',      'USER',              true, false, now() + (random() * interval '500 milliseconds')),
    ('alice@vtuan.js',             crypt('123456', gen_salt('bf', 10)), 'Alice Johnson',     'USER',              true, false, now() + (random() * interval '500 milliseconds')),
    ('bob@vtuan.js',               crypt('123456', gen_salt('bf', 10)), 'Bob Smith',         'USER',              true, false, now() + (random() * interval '500 milliseconds')),
    ('charlie@vtuan.js',           crypt('123456', gen_salt('bf', 10)), 'Charlie Brown',     'USER',              true, false, now() + (random() * interval '500 milliseconds')),
    ('diana@vtuan.js',             crypt('123456', gen_salt('bf', 10)), 'Diana Prince',      'USER',              true, false, now() + (random() * interval '500 milliseconds')),
    ('eve@vtuan.js',               crypt('123456', gen_salt('bf', 10)), 'Eve Adams',         'USER',              true, false, now() + (random() * interval '500 milliseconds')),
    ('frank@vtuan.js',             crypt('123456', gen_salt('bf', 10)), 'Frank Castle',      'USER',              true, false, now() + (random() * interval '500 milliseconds')),
    ('inactive.user@vtuan.js',     crypt('123456', gen_salt('bf', 10)), 'Inactive User',     'USER',              false, false, now() + (random() * interval '500 milliseconds'))
ON CONFLICT (email) DO NOTHING;

-- ============================================================
-- Apps
-- ============================================================
INSERT INTO apps (id, description)
VALUES
    ('app-iam',     'Identity and Access Management'),
    ('app-wms',     'Warehouse Management System'),
    ('app-crm',     'Customer Relationship Management'),
    ('app-finance', 'Finance and Accounting'),
    ('app-hr',      'Human Resources')
ON CONFLICT (id) DO NOTHING;

-- ============================================================
-- Roles
-- ============================================================
INSERT INTO roles (id, name, app_id, description, created_at)
VALUES
    ('role-org-admin',       'Org Admin',       'app-iam',     'Full organization administration access', now() + (random() * interval '500 milliseconds')),
    ('role-org-viewer',      'Org Viewer',      'app-iam',     'Read-only organization access', now() + (random() * interval '500 milliseconds')),
    ('role-org-operator',    'Org Operator',    'app-iam',     'Organization operational access', now() + (random() * interval '500 milliseconds')),
    ('role-manager',         'Manager',         'app-wms',     'Team manager with reporting access', now() + (random() * interval '500 milliseconds')),
    ('role-developer',       'Developer',       'app-wms',     'Software developer access', now() + (random() * interval '500 milliseconds')),
    ('role-hr-manager',      'HR Manager',      'app-hr',      'Human resources manager', now() + (random() * interval '500 milliseconds')),
    ('role-finance-manager', 'Finance Manager', 'app-finance', 'Finance team manager', now() + (random() * interval '500 milliseconds')),
    ('role-support-agent',   'Support Agent',   'app-crm',     'Customer support agent access', now() + (random() * interval '500 milliseconds')),
    ('role-content-creator', 'Content Creator', 'app-crm',     'Content creation and management', now() + (random() * interval '500 milliseconds')),
    ('role-data-analyst',    'Data Analyst',    'app-wms',     'Data analytics and reporting access', now() + (random() * interval '500 milliseconds'))
ON CONFLICT DO NOTHING;

-- ============================================================
-- Organizations  (owner = internal.admin@vtuan.js)
-- ============================================================
INSERT INTO organizations (id, code, name, apps, owner_id, created_by_id, created_at)
SELECT o.id, o.code, o.name, o.apps::text[], admin.id, admin.id, now() + (random() * interval '500 milliseconds')
FROM (VALUES
    ('org-alpha',   'ALPHA',   'Alpha Corporation', ARRAY['app-iam','app-wms','app-crm']),
    ('org-beta',    'BETA',    'Beta Technologies',  ARRAY['app-iam','app-wms','app-hr']),
    ('org-gamma',   'GAMMA',   'Gamma Industries',   ARRAY['app-iam','app-wms']),
    ('org-delta',   'DELTA',   'Delta Solutions',    ARRAY['app-iam','app-finance']),
    ('org-epsilon', 'EPSILON', 'Epsilon Labs',       ARRAY['app-iam','app-wms','app-crm']),
    ('org-zeta',    'ZETA',    'Zeta Ventures',      ARRAY['app-iam']),
    ('org-eta',     'ETA',     'Eta Systems',        ARRAY['app-iam']),
    ('org-theta',   'THETA',   'Theta Networks',     ARRAY['app-iam']),
    ('org-iota',    'IOTA',    'Iota Digital',       ARRAY['app-iam','app-crm']),
    ('org-kappa',   'KAPPA',   'Kappa Innovations',  ARRAY['app-iam','app-hr'])
) AS o(id, code, name, apps)
CROSS JOIN (SELECT id FROM users WHERE email = 'internal.admin@vtuan.js') AS admin
ON CONFLICT DO NOTHING;

-- ============================================================
-- Org Members
-- ============================================================
INSERT INTO org_members (org_id, user_id, job_title, is_main_contact, created_by_id, created_at)
SELECT m.org_id, u.id, m.job_title, m.is_main, admin.id, now() + (random() * interval '500 milliseconds')
FROM (VALUES
    ('org-alpha',   'internal.admin@vtuan.js',    'role-org-admin',       'Administrator',     true),
    ('org-alpha',   'alice@vtuan.js',              'role-developer',       'Lead Developer',    false),
    ('org-alpha',   'bob@vtuan.js',                'role-developer',       'Backend Developer', false),
    ('org-beta',    'internal.admin@vtuan.js',     'role-org-admin',       'Administrator',     true),
    ('org-beta',    'charlie@vtuan.js',             'role-manager',         'Product Manager',   true),
    ('org-beta',    'diana@vtuan.js',               'role-hr-manager',      'HR Director',       false),
    ('org-gamma',   'internal.operator@vtuan.js',  'role-org-operator',    'Operations Lead',   true),
    ('org-gamma',   'eve@vtuan.js',                'role-support-agent',   'Support Lead',      false),
    ('org-delta',   'internal.viewer@vtuan.js',    'role-org-viewer',      'Auditor',           false),
    ('org-delta',   'frank@vtuan.js',               'role-finance-manager', 'CFO',               true),
    ('org-epsilon', 'user@vtuan.js',               'role-developer',       'Senior Developer',  false),
    ('org-epsilon', 'alice@vtuan.js',              'role-data-analyst',    'Data Analyst',      false)
) AS m(org_id, email, role_id, job_title, is_main)
JOIN users u ON u.email = m.email
CROSS JOIN (SELECT id FROM users WHERE email = 'internal.admin@vtuan.js') AS admin
ON CONFLICT (user_id, org_id) DO NOTHING;

-- Assign each member their seeded role via the org_member_roles junction.
INSERT INTO org_member_roles (org_member_id, role_id, created_by_id)
SELECT om.id, m.role_id, admin.id
FROM (VALUES
    ('org-alpha',   'internal.admin@vtuan.js',    'role-org-admin'),
    ('org-alpha',   'alice@vtuan.js',              'role-developer'),
    ('org-alpha',   'bob@vtuan.js',                'role-developer'),
    ('org-beta',    'internal.admin@vtuan.js',     'role-org-admin'),
    ('org-beta',    'charlie@vtuan.js',             'role-manager'),
    ('org-beta',    'diana@vtuan.js',               'role-hr-manager'),
    ('org-gamma',   'internal.operator@vtuan.js',  'role-org-operator'),
    ('org-gamma',   'eve@vtuan.js',                'role-support-agent'),
    ('org-delta',   'internal.viewer@vtuan.js',    'role-org-viewer'),
    ('org-delta',   'frank@vtuan.js',               'role-finance-manager'),
    ('org-epsilon', 'user@vtuan.js',               'role-developer'),
    ('org-epsilon', 'alice@vtuan.js',              'role-data-analyst')
) AS m(org_id, email, role_id)
JOIN users u ON u.email = m.email
JOIN org_members om ON om.org_id = m.org_id AND om.user_id = u.id
CROSS JOIN (SELECT id FROM users WHERE email = 'internal.admin@vtuan.js') AS admin
ON CONFLICT DO NOTHING;

-- ============================================================
-- Feature Flags
-- ============================================================
-- `inverse=false` → org_ids is an allowlist (only listed orgs enabled);
-- `inverse=true`  → org_ids is a denylist (listed orgs disabled, everyone else enabled).
INSERT INTO feature_flags (id, name, description, enabled, inverse, created_by_id, created_at)
SELECT f.id, f.name, f.description, f.enabled, f.inverse, admin.id, now() + (random() * interval '500 milliseconds')
FROM (VALUES
    -- Adds a random offset between 0 and 500 milliseconds to the current time
    ('ff-dark-mode',       'DARK_MODE',        'Dark Mode UI theme',                   true,  false),
    ('ff-new-dashboard',   'NEW_DASHBOARD',    'Redesigned dashboard layout',           true,  false),
    ('ff-advanced-search', 'ADVANCED_SEARCH',  'Advanced search with filters',          true,  false),
    ('ff-two-factor-auth', 'TWO_FACTOR_AUTH',  'Two-factor authentication support',     true,  false),
    ('ff-api-v2',          'API_V2',           'API version 2 endpoints',               false, true),
    ('ff-bulk-ops',        'BULK_OPERATIONS',  'Bulk create/update/delete operations',  false, true),
    ('ff-analytics',       'ANALYTICS',        'Advanced analytics dashboard',          true,  true),
    ('ff-notifications',   'NOTIFICATIONS',    'Push notification support',             true,  false),
    ('ff-export',          'EXPORT',           'Data export to CSV/Excel',              true,  false),
    ('ff-audit-log',       'AUDIT_LOG',        'Detailed audit logging',                false, true)
) AS f(id, name, description, enabled, inverse)
CROSS JOIN (SELECT id FROM users WHERE email = 'internal.admin@vtuan.js') AS admin
ON CONFLICT DO NOTHING;

-- ============================================================
-- Config Keys
-- ============================================================
INSERT INTO config_keys (id, name, description, created_by_id, created_at)
SELECT k.id, k.name, k.description, admin.id, now() + (random() * interval '500 milliseconds')
FROM (VALUES
    ('cfg-max-members',     'MAX_MEMBERS_PER_ORG',    'Maximum members per organization'),
    ('cfg-session-timeout', 'SESSION_TIMEOUT_MINUTES','Session timeout in minutes'),
    ('cfg-max-orgs',        'MAX_ORGS_PER_USER',      'Maximum organizations per user'),
    ('cfg-email-domains',   'ALLOWED_EMAIL_DOMAINS',  'Comma-separated allowed email domains'),
    ('cfg-storage-limit',   'STORAGE_LIMIT_GB',       'Storage limit in gigabytes'),
    ('cfg-api-rate-limit',  'API_RATE_LIMIT',         'API rate limit per hour'),
    ('cfg-max-roles',       'MAX_ROLES_PER_ORG',      'Maximum roles per organization'),
    ('cfg-password-expiry', 'PASSWORD_EXPIRY_DAYS',   'Password expiry in days (0 = never)'),
    ('cfg-login-attempts',  'MAX_LOGIN_ATTEMPTS',     'Maximum failed login attempts before lock'),
    ('cfg-mfa-required',    'MFA_REQUIRED',           'Require MFA for all org members')
) AS k(id, name, description)
CROSS JOIN (SELECT id FROM users WHERE email = 'internal.admin@vtuan.js') AS admin
ON CONFLICT DO NOTHING;

-- ============================================================
-- Feature Flag Orgs
-- ============================================================
INSERT INTO feature_flag_orgs (feature_flag_id, org_id, created_by_id, created_at)
SELECT ff.id, o.id, admin.id, now() + (random() * interval '500 milliseconds')
FROM (VALUES
    ('ff-dark-mode',       'org-alpha'),
    ('ff-dark-mode',       'org-beta'),
    ('ff-new-dashboard',   'org-alpha'),
    ('ff-new-dashboard',   'org-beta'),
    ('ff-new-dashboard',   'org-gamma'),
    ('ff-advanced-search', 'org-alpha'),
    ('ff-two-factor-auth', 'org-alpha'),
    ('ff-two-factor-auth', 'org-beta'),
    ('ff-analytics',       'org-delta'),
    ('ff-notifications',   'org-epsilon'),
    ('ff-export',          'org-alpha'),
    ('ff-export',          'org-delta')
) AS pairs(ff_id, org_id)
JOIN feature_flags  ff ON ff.id = pairs.ff_id
JOIN organizations  o  ON o.id  = pairs.org_id
CROSS JOIN (SELECT id FROM users WHERE email = 'internal.admin@vtuan.js') AS admin
ON CONFLICT DO NOTHING;

-- ============================================================
-- Org Configs
-- ============================================================
INSERT INTO org_configs (org_id, key_id, value, created_by_id, created_at)
SELECT o.id, k.id, cv.val, admin.id, now() + (random() * interval '500 milliseconds')
FROM (VALUES
    ('org-alpha',   'cfg-max-members',    '100'),
    ('org-alpha',   'cfg-session-timeout','30'),
    ('org-alpha',   'cfg-api-rate-limit', '1000'),
    ('org-beta',    'cfg-max-members',    '50'),
    ('org-beta',    'cfg-session-timeout','60'),
    ('org-beta',    'cfg-password-expiry','90'),
    ('org-gamma',   'cfg-max-members',    '200'),
    ('org-gamma',   'cfg-mfa-required',   'true'),
    ('org-delta',   'cfg-max-members',    '25'),
    ('org-delta',   'cfg-storage-limit',  '100'),
    ('org-epsilon', 'cfg-api-rate-limit', '500'),
    ('org-epsilon', 'cfg-max-roles',      '20')
) AS cv(org_id, key_id, val)
JOIN organizations o ON o.id = cv.org_id
JOIN config_keys   k ON k.id = cv.key_id
CROSS JOIN (SELECT id FROM users WHERE email = 'internal.admin@vtuan.js') AS admin
ON CONFLICT (org_id, key_id) DO NOTHING;

-- +goose Down

DELETE FROM org_configs        WHERE org_id IN (SELECT id FROM organizations WHERE id LIKE 'org-%');
DELETE FROM feature_flag_orgs  WHERE feature_flag_id LIKE 'ff-%';
DELETE FROM org_member_roles   WHERE role_id LIKE 'role-%';
DELETE FROM org_members        WHERE org_id LIKE 'org-%';
DELETE FROM organizations      WHERE id LIKE 'org-%';
DELETE FROM feature_flags      WHERE id LIKE 'ff-%';
DELETE FROM config_keys        WHERE id LIKE 'cfg-%';
DELETE FROM roles              WHERE id LIKE 'role-%';
DELETE FROM apps               WHERE id LIKE 'app-%';
DELETE FROM user_codes;
DELETE FROM tokens;
DELETE FROM refresh_tokens;
DELETE FROM audit_logs;
DELETE FROM outbox_events;
DELETE FROM processed_events;
UPDATE users SET created_by_id = NULL, updated_by_id = NULL
    WHERE created_by_id IN (SELECT id FROM users WHERE email LIKE '%@vtuan.js')
       OR updated_by_id IN (SELECT id FROM users WHERE email LIKE '%@vtuan.js');
DELETE FROM users              WHERE email LIKE '%@vtuan.js';
