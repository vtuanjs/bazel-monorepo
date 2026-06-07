-- +goose Up

ALTER TABLE organizations ADD COLUMN IF NOT EXISTS app TEXT;

-- +goose Down

ALTER TABLE organizations DROP COLUMN IF EXISTS app;
