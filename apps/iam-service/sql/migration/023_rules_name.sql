-- +goose Up
-- Rules gain a human-friendly `name`, unique per label (label_id, name). Added
-- nullable (expand-contract) so existing rows survive the migration; the API/UI
-- and refdata set it on every new write, and refdata becomes idempotent by
-- (label_id, name) instead of a slug id. The unique index is partial so soft-
-- deleted rows and legacy NULL-named rows don't collide.
ALTER TABLE rules ADD COLUMN IF NOT EXISTS name TEXT;

CREATE UNIQUE INDEX IF NOT EXISTS rules_label_name_idx
    ON rules (label_id, name) WHERE deleted_at IS NULL AND name IS NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS rules_label_name_idx;
ALTER TABLE rules DROP COLUMN IF EXISTS name;
