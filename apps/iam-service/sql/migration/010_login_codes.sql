-- +goose Up

CREATE TABLE IF NOT EXISTS login_codes (
  id         TEXT        PRIMARY KEY DEFAULT uuid_generate_v7(),
  user_id    TEXT        NOT NULL REFERENCES users(id),
  code       TEXT        NOT NULL UNIQUE,
  expires_at TIMESTAMPTZ NOT NULL,
  used_at    TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS login_codes_code_idx ON login_codes(code);
CREATE INDEX IF NOT EXISTS login_codes_user_id_idx ON login_codes(user_id);

-- +goose Down

DROP TABLE IF EXISTS login_codes;
