-- +goose Up
ALTER TABLE rule_label_fields DROP COLUMN IF EXISTS name;

-- +goose Down
ALTER TABLE rule_label_fields ADD COLUMN IF NOT EXISTS name TEXT NOT NULL DEFAULT '';
