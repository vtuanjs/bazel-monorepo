-- +goose Up

-- debezium_heartbeat: Debezium periodically upserts this row (heartbeat.action.query)
-- so the logical replication slot keeps advancing even when outbox_events is idle.
-- Without it, an idle slot pins WAL and risks max_slot_wal_keep_size pressure.
-- The publication is created by Debezium itself (publication.autocreate.mode=filtered),
-- so it is intentionally NOT defined here — keeping CREATE PUBLICATION out of the
-- sqlc-parsed schema.sql.
CREATE TABLE IF NOT EXISTS debezium_heartbeat (
    id         INT         PRIMARY KEY,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down

DROP TABLE IF EXISTS debezium_heartbeat;
