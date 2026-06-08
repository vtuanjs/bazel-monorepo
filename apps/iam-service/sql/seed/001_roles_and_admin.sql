-- +goose Up

INSERT INTO users (email, password, name, role)
VALUES (
    'admin@example.com',
    crypt('password123', gen_salt('bf', 10)),
    'Admin',
    'INTERNAL_ADMIN'
)
ON CONFLICT DO NOTHING;

-- +goose Down

DELETE FROM users WHERE email = 'admin@example.com';
DELETE FROM roles WHERE id IN ('INTERNAL_ADMIN', 'INTERNAL_VIEWER', 'INTERNAL_OPERATOR', 'USER');
