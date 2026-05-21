-- +goose Up

SET search_path TO iam, public;

-- Global roles (organization_id IS NULL = system-wide)
INSERT INTO roles (name, description)
VALUES
    ('admin',  'Full system access'),
    ('member', 'Standard member access')
ON CONFLICT DO NOTHING;

-- Default admin user  (password: changeme — update before production)
INSERT INTO users (email, password, first_name, last_name)
VALUES (
    'admin@example.com',
    crypt('password123', gen_salt('bf', 10)),
    'Admin',
    'User'
)
ON CONFLICT DO NOTHING;

-- Assign admin role to the admin user
INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id
FROM   users u
JOIN   roles r ON r.name = 'admin' AND r.organization_id IS NULL
WHERE  u.email = 'admin@example.com'
ON CONFLICT DO NOTHING;

-- +goose Down

DELETE FROM user_roles
WHERE user_id = (SELECT id FROM users WHERE email = 'admin@example.com')
  AND role_id = (SELECT id FROM roles  WHERE name = 'admin' AND organization_id IS NULL);

DELETE FROM users WHERE email = 'admin@example.com';

DELETE FROM roles WHERE name IN ('admin', 'member') AND organization_id IS NULL;
