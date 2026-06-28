-- +goose Up

-- Install pg_partman (requires pg_partman to be available on the server)
CREATE SCHEMA IF NOT EXISTS partman;
CREATE EXTENSION IF NOT EXISTS pg_partman SCHEMA partman;

-- Step 1: Preserve existing data
ALTER TABLE audit_logs RENAME TO audit_logs_unpartitioned;

-- Step 2: Create new partitioned table — RANGE by requested_at (monthly).
-- PRIMARY KEY must include the partition column (PostgreSQL requirement).
CREATE TABLE audit_logs (
    id           TEXT        NOT NULL,
    trace_id     TEXT        NOT NULL DEFAULT '',
    url          TEXT        NOT NULL DEFAULT '',
    header       JSONB       NOT NULL DEFAULT '{}',
    request      JSONB       NOT NULL DEFAULT '{}',
    response     JSONB       NOT NULL DEFAULT '{}',
    status       TEXT        NOT NULL DEFAULT '',
    err          TEXT        NOT NULL DEFAULT '',
    requested_at TIMESTAMPTZ NOT NULL,
    responded_at TIMESTAMPTZ NOT NULL,
    duration     BIGINT      NOT NULL DEFAULT 0,
    org_id       TEXT        NOT NULL DEFAULT '',
    user_id      TEXT,
    source       TEXT        NOT NULL DEFAULT '',
    PRIMARY KEY (id, requested_at)
) PARTITION BY RANGE (requested_at);

-- Step 3: Register level-1 range partitioning with pg_partman.
-- Creates current month + p_premake future monthly partitions.
SELECT partman.create_parent(
    p_parent_table => 'public.audit_logs',
    p_control      => 'requested_at',
    p_interval     => '1 month',
    p_premake      => 3
);

-- Step 4: Indexes — propagate to all existing and future partitions.
CREATE INDEX ON audit_logs (user_id);

-- Step 6: Migrate existing data into the partitioned table.
INSERT INTO audit_logs SELECT * FROM audit_logs_unpartitioned;

DROP TABLE audit_logs_unpartitioned;

-- +goose Down

DROP TABLE IF EXISTS audit_logs;
DROP EXTENSION IF EXISTS pg_partman;
