package auditlog

import (
	"context"
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/database"
)

// store persists audit records. It is the only layer that touches the database.
type store struct {
	db database.DB
}

func newStore(db database.DB) *store {
	return &store{db: db}
}

// batchInsertSQL uses unnest to insert every row in a single round-trip. Bulk
// insert is exempt from the sqlc-only rule (see go-code-style.md).
const batchInsertSQL = `
INSERT INTO audit_logs
    (id, trace_id, url, header, request, response, status, err, requested_at, responded_at, duration, org_id, user_id, source)
SELECT
    unnest($1::text[]),
    unnest($2::text[]),
    unnest($3::text[]),
    unnest($4::text[])::jsonb,
    unnest($5::text[])::jsonb,
    unnest($6::text[])::jsonb,
    unnest($7::text[]),
    unnest($8::text[]),
    unnest($9::timestamptz[]),
    unnest($10::timestamptz[]),
    unnest($11::bigint[]),
    unnest($12::text[]),
    unnest($13::text[]),
    unnest($14::text[])
ON CONFLICT (id, requested_at) DO NOTHING
`

// batchInsert writes all logs in one statement. An empty batch is a no-op.
// ON CONFLICT DO NOTHING keeps re-delivered Kafka records idempotent.
func (s *store) batchInsert(ctx context.Context, logs []AuditLog) error {
	if len(logs) == 0 {
		return nil
	}

	ids := make([]string, len(logs))
	traceIDs := make([]string, len(logs))
	urls := make([]string, len(logs))
	headers := make([]string, len(logs))
	requests := make([]string, len(logs))
	responses := make([]string, len(logs))
	statuses := make([]string, len(logs))
	errsCol := make([]string, len(logs))
	requestedAts := make([]time.Time, len(logs))
	respondedAts := make([]time.Time, len(logs))
	durations := make([]int64, len(logs))
	orgIDs := make([]string, len(logs))
	userIDs := make([]*string, len(logs))
	sources := make([]string, len(logs))

	for i, l := range logs {
		ids[i] = l.ID
		traceIDs[i] = l.TraceID
		urls[i] = l.URL
		headers[i] = jsonOrEmpty(l.Header)
		requests[i] = jsonOrEmpty(l.Request)
		responses[i] = jsonOrEmpty(l.Response)
		statuses[i] = l.Status
		errsCol[i] = l.Err
		requestedAts[i] = l.RequestedAt
		respondedAts[i] = l.RespondedAt
		durations[i] = l.Duration
		orgIDs[i] = l.OrgID
		userIDs[i] = l.UserID
		sources[i] = l.Source
	}

	_, err := s.db.Exec(ctx, batchInsertSQL,
		ids, traceIDs, urls,
		headers, requests, responses,
		statuses, errsCol,
		requestedAts, respondedAts,
		durations, orgIDs, userIDs, sources,
	)
	return err
}

// jsonOrEmpty normalises a nil/empty raw payload to a valid empty JSON object so
// the jsonb cast never fails.
func jsonOrEmpty(raw []byte) string {
	if len(raw) == 0 {
		return "{}"
	}
	return string(raw)
}
