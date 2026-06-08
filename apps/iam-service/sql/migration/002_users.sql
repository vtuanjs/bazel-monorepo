-- +goose Up

CREATE TYPE internal_role AS ENUM ('INTERNAL_ADMIN', 'INTERNAL_VIEWER', 'INTERNAL_OPERATOR', 'USER');

CREATE TABLE IF NOT EXISTS users (
    id                   TEXT        PRIMARY KEY DEFAULT uuid_generate_v7(),
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at           TIMESTAMPTZ,
    deleted_at           TIMESTAMPTZ,
    version              INT         NOT NULL DEFAULT 0,
    created_by_id        TEXT        REFERENCES users(id),
    updated_by_id        TEXT        REFERENCES users(id),

    role                 internal_role,
    email                TEXT        NOT NULL UNIQUE,
    password             TEXT        NOT NULL,

    salutation           TEXT,
    first_name           TEXT,
    last_name            TEXT,
    name                 TEXT        NOT NULL,

    avatar_url           TEXT,
    last_login           TIMESTAMPTZ,
    change_pass_required BOOLEAN     NOT NULL DEFAULT TRUE,
    locked               BOOLEAN     NOT NULL DEFAULT FALSE,
    activated            BOOLEAN     NOT NULL DEFAULT FALSE,
    ref_id               TEXT,
    ref_description      TEXT
);

CREATE TABLE IF NOT EXISTS refresh_tokens (
    id               TEXT        PRIMARY KEY DEFAULT uuid_generate_v7(),
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ,
    version          INT         NOT NULL DEFAULT 0,

    user_id          TEXT        NOT NULL REFERENCES users(id),
    refresh_token_id TEXT        NOT NULL,
    device_info      JSONB,
    expired_at       TIMESTAMPTZ NOT NULL
);

CREATE TABLE IF NOT EXISTS user_codes (
    id         TEXT        PRIMARY KEY DEFAULT uuid_generate_v7(),
    user_id    TEXT        NOT NULL REFERENCES users(id),
    code       TEXT        NOT NULL UNIQUE,
    kind       TEXT        NOT NULL,  -- 'EMAIL_VERIFICATION' | 'PASSWORD_RESET' | 'LOGIN_CODE'
    expires_at TIMESTAMPTZ NOT NULL,
    used_at    TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS user_codes_code_idx         ON user_codes(code);
CREATE INDEX IF NOT EXISTS user_codes_user_id_kind_idx ON user_codes(user_id, kind);

-- +goose Down

DROP TABLE IF EXISTS user_codes;
DROP TABLE IF EXISTS refresh_tokens;
DROP TABLE IF EXISTS users;
DROP TYPE IF EXISTS internal_role;
