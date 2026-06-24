package eventstore

import (
	"context"
	"encoding/json"

	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/kafka"
	"github.com/vtuanjsorg/monorepo/libs/go/outboxevent"

	"github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/event_store/db"
)

type outboxEvents struct {
	q db.Querier
}

// NewOutboxEvents returns an outboxevent.OutboxEvents backed by the outbox_events table.
func NewOutboxEvents() outboxevent.OutboxEvents {
	return &outboxEvents{q: db.New()}
}

// Insert writes one event into the transactional outbox. The caller passes the
// same DBTX that owns the business write so the event is committed atomically
// with it; a relay (Debezium) later ships rows to Kafka. The header_* columns
// are populated from kafka.ContextToHeaders — stored as separate columns (not
// jsonb) so Debezium's HeaderFrom SMT can map each to its x-* Kafka header,
// letting the consumer rebuild the request context via kafka.HeadersToContext.
func (r *outboxEvents) Insert(ctx context.Context, dbtx database.DBTX, input outboxevent.OutboxEventInsert) error {
	payload, err := json.Marshal(input.Payload)
	if err != nil {
		return err
	}
	header := kafka.ContextToHeaders(ctx)
	return r.q.InsertOutboxEvent(ctx, dbtx, db.InsertOutboxEventParams{
		AggregateID:       input.AggregateID,
		AggregateType:     input.AggregateType,
		EventType:         input.EventType,
		Payload:           payload,
		HeaderUserID:      header[kafka.HeaderUserID],
		HeaderJti:         header[kafka.HeaderJTI],
		HeaderRequestID:   header[kafka.HeaderRequestID],
		HeaderOrgID:       header[kafka.HeaderOrgID],
		HeaderRole:        header[kafka.HeaderRole],
		HeaderOrgCode:     header[kafka.HeaderOrgCode],
		HeaderOrgRoles:    header[kafka.HeaderOrgRoles],
		HeaderTraceparent: header[kafka.HeaderTraceParent],
		HeaderTracestate:  header[kafka.HeaderTraceState],
	})
}
