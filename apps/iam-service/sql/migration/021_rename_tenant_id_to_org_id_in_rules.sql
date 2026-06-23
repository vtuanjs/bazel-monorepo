-- +goose Up
ALTER TABLE rules RENAME COLUMN tenant_id TO org_id;

-- +goose Down
ALTER TABLE rules RENAME COLUMN org_id TO tenant_id;
