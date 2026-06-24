-- +goose Up
ALTER TABLE outbox_events
    ADD COLUMN header_traceparent text NOT NULL DEFAULT '',
    ADD COLUMN header_tracestate  text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE outbox_events
    DROP COLUMN header_traceparent,
    DROP COLUMN header_tracestate;
