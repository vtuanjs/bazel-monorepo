-- +goose Up
CREATE TABLE IF NOT EXISTS counters (
    org_id      TEXT        NOT NULL,
    name        TEXT        NOT NULL,
    last_date   DATE        NOT NULL DEFAULT CURRENT_DATE,
    current_val INT         NOT NULL DEFAULT 0,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (org_id, name)
);

-- +goose Down
DROP TABLE IF EXISTS counters;
