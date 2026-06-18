-- +goose Up

ALTER TABLE audit_logs ADD COLUMN IF NOT EXISTS user_id TEXT;

CREATE INDEX IF NOT EXISTS idx_audit_logs_user_id ON audit_logs (user_id);

-- +goose Down

DROP INDEX IF EXISTS idx_audit_logs_user_id;
ALTER TABLE audit_logs DROP COLUMN IF EXISTS user_id;
