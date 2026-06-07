-- +goose Up

CREATE TABLE IF NOT EXISTS user_codes (
  id         TEXT        PRIMARY KEY DEFAULT uuid_generate_v7(),
  user_id    TEXT        NOT NULL REFERENCES users(id),
  code       TEXT        NOT NULL UNIQUE,
  kind       TEXT        NOT NULL,  -- 'EMAIL_VERIFICATION' | 'PASSWORD_RESET' | 'LOGIN_CODE'
  expires_at TIMESTAMPTZ NOT NULL,
  used_at    TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS user_codes_code_idx ON user_codes(code);
CREATE INDEX IF NOT EXISTS user_codes_user_id_kind_idx ON user_codes(user_id, kind);

-- +goose Down

DROP TABLE IF EXISTS user_codes;
