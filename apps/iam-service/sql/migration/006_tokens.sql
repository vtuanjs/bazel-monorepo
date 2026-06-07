-- +goose Up

CREATE TABLE IF NOT EXISTS tokens (
    id         TEXT        PRIMARY KEY DEFAULT uuid_generate_v7(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    user_id    TEXT        NOT NULL REFERENCES users(id),
    jti        TEXT        NOT NULL UNIQUE,
    kind       TEXT        NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ
);

-- +goose Down

DROP TABLE IF EXISTS tokens;
