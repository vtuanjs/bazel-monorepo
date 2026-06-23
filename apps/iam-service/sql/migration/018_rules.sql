-- +goose Up

CREATE TABLE IF NOT EXISTS rule_labels (
    id              TEXT        PRIMARY KEY,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ,
    deleted_at      TIMESTAMPTZ,
    version         INT         NOT NULL DEFAULT 0,
    created_by_id   TEXT        REFERENCES users(id),
    updated_by_id   TEXT        REFERENCES users(id),

    key             TEXT        UNIQUE NOT NULL,
    name            TEXT        NOT NULL,
    description     TEXT,
    result_strategy TEXT        NOT NULL DEFAULT 'FIRST_MATCH',
    default_output  JSONB
);

CREATE TABLE IF NOT EXISTS rules (
    id              TEXT        PRIMARY KEY,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ,
    deleted_at      TIMESTAMPTZ,
    version         INT         NOT NULL DEFAULT 0,
    created_by_id   TEXT        REFERENCES users(id),
    updated_by_id   TEXT        REFERENCES users(id),

    label_id        TEXT        NOT NULL REFERENCES rule_labels(id),
    tenant_id       TEXT,
    priority        INT         NOT NULL DEFAULT 0,
    condition_expr  TEXT        NOT NULL,
    output_expr     TEXT        NOT NULL,
    enabled         BOOLEAN     NOT NULL DEFAULT TRUE,
    description     TEXT
);

CREATE INDEX IF NOT EXISTS rules_label_enabled_priority_idx
    ON rules (label_id, enabled, priority) WHERE deleted_at IS NULL;

-- +goose Down

DROP TABLE IF EXISTS rules;
DROP TABLE IF EXISTS rule_labels;
