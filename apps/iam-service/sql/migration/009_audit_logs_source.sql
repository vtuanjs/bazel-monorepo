-- +goose Up

ALTER TABLE audit_logs ADD COLUMN IF NOT EXISTS source TEXT NOT NULL DEFAULT '';

-- +goose Down

ALTER TABLE audit_logs DROP COLUMN IF EXISTS source;
