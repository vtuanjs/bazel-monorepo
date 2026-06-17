-- +goose Up

-- debezium_heartbeat: Debezium periodically upserts this row (heartbeat.action.query)
-- so the logical replication slot keeps advancing even when outbox_events is idle.
-- Without it, an idle slot pins WAL and risks max_slot_wal_keep_size pressure.
CREATE TABLE IF NOT EXISTS debezium_heartbeat (
    id         INT         PRIMARY KEY,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- iam_outbox_pub: publication the connector consumes (publication.autocreate.mode=disabled).
-- Created here, manually, so the connector role does NOT need to own the tables or hold
-- CREATE on the database (which Debezium's autocreate would otherwise require).
-- Lives only in this goose migration, never in the sqlc-parsed schema.sql.
-- +goose StatementBegin
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_publication WHERE pubname = 'iam_outbox_pub'
    ) THEN
        CREATE PUBLICATION iam_outbox_pub
            FOR TABLE public.outbox_events, public.debezium_heartbeat;
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down

DROP PUBLICATION IF EXISTS iam_outbox_pub;
DROP TABLE IF EXISTS debezium_heartbeat;
