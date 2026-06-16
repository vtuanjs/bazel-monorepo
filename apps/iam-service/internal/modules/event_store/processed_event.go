package eventstore

import (
	"context"

	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/errorevent"

	"github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/event_store/db"
)

type processingEvent struct {
	q db.Querier
}

// NewProcessingEvent returns an errorevent.ProcessingEvent backed by the
// processed_events table.
func NewProcessingEvent() errorevent.ProcessingEvent {
	return &processingEvent{q: db.New()}
}

// Save upserts the processing state of a consumed event (status, attempt count,
// last error) keyed by event ID, for idempotency and error tracking. It matches
// the interface contract and does not return an error; a failed write is
// recorded on the tracing span by the generated query.
func (r *processingEvent) Save(ctx context.Context, dbtx database.DBTX, input errorevent.ProcessingEventSaveInput) {
	_ = r.q.SaveProcessedEvent(ctx, dbtx, db.SaveProcessedEventParams{
		ID:           input.ID,
		TraceID:      input.TraceID,
		Topic:        input.Topic,
		Payload:      input.Payload,
		Err:          input.Err,
		AttemptCount: int32(input.AttemptCount),
		Status:       input.Status,
		UpdatedAt:    input.UpdatedAt,
	})
}
