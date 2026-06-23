-- +goose Up

-- Typed fields a label exposes for its rule builder. Each field is one fact the
-- label's rules evaluate against, with a type that constrains which operators
-- and value inputs are valid. The UI reads these to render field → operator →
-- value; the server validates submitted clauses against them before compiling
-- to the rule's condition_expr (CEL).
CREATE TABLE IF NOT EXISTS rule_label_fields (
    id              TEXT        PRIMARY KEY,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ,
    deleted_at      TIMESTAMPTZ,
    version         INT         NOT NULL DEFAULT 0,
    created_by_id   TEXT        REFERENCES users(id),
    updated_by_id   TEXT        REFERENCES users(id),

    label_id        TEXT        NOT NULL REFERENCES rule_labels(id),
    key             TEXT        NOT NULL,   -- CEL fact variable name, e.g. "price"
    name            TEXT        NOT NULL,   -- display label
    field_type      TEXT        NOT NULL,   -- ORG | NUMBER | STRING | BOOL | SELECT
    options         JSONB,                  -- SELECT: [{"value":..,"label":..}]; ORG: source hint
    required        BOOLEAN     NOT NULL DEFAULT FALSE,
    sort_order      INT         NOT NULL DEFAULT 0,

    UNIQUE (label_id, key)
);

CREATE INDEX IF NOT EXISTS rule_label_fields_label_idx
    ON rule_label_fields (label_id, sort_order) WHERE deleted_at IS NULL;

-- Structured clauses the builder produced, kept alongside the compiled
-- condition_expr so a saved rule can be re-opened in the builder for editing.
-- Shape: {"logic":"AND","clauses":[{"field":..,"op":..,"value":..}]}.
ALTER TABLE rules ADD COLUMN IF NOT EXISTS clauses_json JSONB;

-- +goose Down

ALTER TABLE rules DROP COLUMN IF EXISTS clauses_json;
DROP TABLE IF EXISTS rule_label_fields;
