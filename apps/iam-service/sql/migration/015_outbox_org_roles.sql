-- +goose Up

-- The outbox header_* columns mirror libs/go/kafka.ContextToHeaders one-to-one.
-- header_roles duplicated the org roles and is dropped; header_org_role is renamed
-- to header_org_roles since org roles are now an array (comma-joined in the column,
-- mapped to the x-org-roles Kafka header by Debezium's HeaderFrom SMT).
ALTER TABLE outbox_events DROP COLUMN IF EXISTS header_roles;
ALTER TABLE outbox_events RENAME COLUMN header_org_role TO header_org_roles;

-- +goose Down

ALTER TABLE outbox_events RENAME COLUMN header_org_roles TO header_org_role;
ALTER TABLE outbox_events ADD COLUMN header_roles TEXT NOT NULL DEFAULT '';
