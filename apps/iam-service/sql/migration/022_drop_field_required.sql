-- +goose Up
ALTER TABLE rule_label_fields DROP COLUMN IF EXISTS required;

-- +goose Down
ALTER TABLE rule_label_fields ADD COLUMN IF NOT EXISTS required BOOLEAN NOT NULL DEFAULT FALSE;
