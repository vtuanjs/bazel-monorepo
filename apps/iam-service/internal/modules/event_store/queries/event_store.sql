-- name: InsertOutboxEvent :exec
INSERT INTO outbox_events (
    aggregate_id, aggregate_type, event_type, payload,
    header_user_id, header_jti, header_request_id,
    header_org_id, header_role, header_org_code, header_org_roles,
    header_traceparent, header_tracestate
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13);

-- name: SaveProcessedEvent :exec
INSERT INTO processed_events (id, trace_id, topic, payload, err, attempt_count, status, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (id) DO UPDATE
SET trace_id      = EXCLUDED.trace_id,
    topic         = EXCLUDED.topic,
    payload       = EXCLUDED.payload,
    err           = EXCLUDED.err,
    attempt_count = EXCLUDED.attempt_count,
    status        = EXCLUDED.status,
    updated_at    = EXCLUDED.updated_at;
