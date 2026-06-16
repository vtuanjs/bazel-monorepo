-- +goose Up

-- outbox_events: transactional outbox; a relay polls rows in created_at order and ships them to Kafka.
-- Header fields are stored as individual columns (not jsonb) because Debezium's
-- HeaderFrom SMT maps table columns to Kafka headers and cannot read jsonb keys.
-- header_* columns mirror libs/go/kafka.ContextToHeaders so a consumer can rebuild
-- the request context via kafka.HeadersToContext (Debezium maps each column to its
-- x-* Kafka header).
CREATE TABLE IF NOT EXISTS outbox_events (
    id                 TEXT        PRIMARY KEY DEFAULT uuid_generate_v7(),
    aggregate_id       TEXT,
    aggregate_type     TEXT        NOT NULL,
    event_type         TEXT        NOT NULL DEFAULT '',
    payload            JSONB       NOT NULL DEFAULT '{}'::jsonb,
    header_user_id     TEXT        NOT NULL DEFAULT '',
    header_jti         TEXT        NOT NULL DEFAULT '',
    header_roles       TEXT        NOT NULL DEFAULT '',
    header_request_id  TEXT        NOT NULL DEFAULT '',
    header_org_id      TEXT        NOT NULL DEFAULT '',
    header_role        TEXT        NOT NULL DEFAULT '',
    header_org_code    TEXT        NOT NULL DEFAULT '',
    header_org_role    TEXT        NOT NULL DEFAULT '',
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_outbox_events_created_at
    ON outbox_events (created_at);

-- processed_events: idempotency + error tracking for consumed events.
CREATE TABLE IF NOT EXISTS processed_events (
    id            TEXT        PRIMARY KEY,
    trace_id      TEXT        NOT NULL DEFAULT '',
    topic         TEXT        NOT NULL,
    payload       JSONB       NOT NULL DEFAULT '{}'::jsonb,
    err           TEXT        NOT NULL DEFAULT '',
    attempt_count INTEGER     NOT NULL DEFAULT 0,
    status        TEXT        NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down

DROP TABLE IF EXISTS processed_events;
DROP TABLE IF EXISTS outbox_events;
