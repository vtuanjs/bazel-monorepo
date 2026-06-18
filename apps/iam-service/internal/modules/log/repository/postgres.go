package repository

import (
	"context"
	"time"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/log/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
)

type logRepo struct {
	db database.DB
}

func NewPostgres(db database.DB) domain.AuditLogRepository {
	return &logRepo{db: db}
}

// batchInsert uses unnest to insert all rows in a single round-trip.
// Bulk insert is exempt from the sqlc-only rule (see go-code-style.md).
const batchInsert = `
INSERT INTO audit_logs
    (id, trace_id, url, header, request, response, status, err, requested_at, responded_at, duration, org_id, source, user_id)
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
`

func (r *logRepo) BatchInsertAuditLogs(ctx context.Context, logs []domain.AuditLog) error {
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
	errs := make([]string, len(logs))
	requestedAts := make([]time.Time, len(logs))
	respondedAts := make([]time.Time, len(logs))
	durations := make([]int64, len(logs))
	orgIDs := make([]string, len(logs))
	sources := make([]string, len(logs))
	userIDs := make([]*string, len(logs))

	for i, l := range logs {
		ids[i] = l.ID
		traceIDs[i] = l.TraceID
		urls[i] = l.URL
		headers[i] = jsonOrEmpty(l.Header)
		requests[i] = jsonOrEmpty(l.Request)
		responses[i] = jsonOrEmpty(l.Response)
		statuses[i] = l.Status
		errs[i] = l.Err
		requestedAts[i] = l.RequestedAt
		respondedAts[i] = l.RespondedAt
		durations[i] = l.Duration
		orgIDs[i] = l.OrgID
		sources[i] = l.Source
		userIDs[i] = l.UserID
	}

	_, err := r.db.Exec(ctx, batchInsert,
		ids, traceIDs, urls,
		headers, requests, responses,
		statuses, errs,
		requestedAts, respondedAts,
		durations, orgIDs, sources, userIDs,
	)
	return err
}

func jsonOrEmpty(raw []byte) string {
	if len(raw) == 0 {
		return "{}"
	}
	return string(raw)
}
