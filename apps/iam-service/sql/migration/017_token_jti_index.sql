-- +goose Up

CREATE INDEX IF NOT EXISTS tokens_jti_idx ON tokens (jti);

-- +goose Down

DROP INDEX IF EXISTS tokens_jti_idx;
