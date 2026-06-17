-- +goose Up
ALTER TABLE config_keys DROP COLUMN IF EXISTS value_type;

-- +goose Down
ALTER TABLE config_keys ADD COLUMN value_type TEXT NOT NULL DEFAULT 'string';
