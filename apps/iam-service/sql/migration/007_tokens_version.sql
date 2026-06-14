-- +goose Up

ALTER TABLE tokens
    ADD COLUMN version    INT         NOT NULL DEFAULT 1,
    ADD COLUMN updated_at TIMESTAMPTZ NOT NULL DEFAULT now();

ALTER TABLE tokens DROP CONSTRAINT tokens_jti_key;

-- +goose Down

ALTER TABLE tokens ADD CONSTRAINT tokens_jti_key UNIQUE (jti);

ALTER TABLE tokens
    DROP COLUMN version,
    DROP COLUMN updated_at;
