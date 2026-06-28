package auditlog

import (
	"context"
	"encoding/json"
	"time"

	auditevent "github.com/vtuanjsorg/monorepo/libs/go/events/auditlog"
	"github.com/vtuanjsorg/monorepo/libs/go/kafka"
	"github.com/vtuanjsorg/monorepo/libs/go/logger"
)

// batchSize caps how many records one handler invocation accumulates before
// flushing to the database.
const batchSize = 100

// batchWindow caps how long one handler invocation spends accumulating before
// flushing, so a steady stream is persisted at least this often instead of
// waiting to fill toward batchSize.
const batchWindow = 2 * time.Second

// Consumer subscribes to the audit topic, decodes each record, and persists
// them in batches via the Service. It owns all Kafka concerns; the service only
// sees domain types.
type Consumer struct {
	svc         *Service
	subscriber  kafka.Subscriber
	log         logger.Logger
	groupID     string
	batchWindow time.Duration
}

func NewConsumer(svc *Service, subscriber kafka.Subscriber, groupID string, log logger.Logger) *Consumer {
	return &Consumer{
		svc:         svc,
		subscriber:  subscriber,
		log:         log,
		groupID:     groupID,
		batchWindow: batchWindow,
	}
}

// Run subscribes to the shared audit topic — every service publishes its
// audit.v1.AuditLog records here, disambiguated by the Source field — and
// blocks until ctx is cancelled.
func (c *Consumer) Run(ctx context.Context) error {
	return kafka.RunSubscriptions(ctx, c.subscriber, []kafka.Subscription{
		{
			Config:  kafka.SubscribeConfig{Topic: auditevent.TopicAuditLog, GroupID: c.groupID},
			Handler: c.handleBatch,
		},
	})
}

// handleBatch accumulates up to batchSize records — the first message plus any
// further records pulled via next — then persists them in one insert. It stops
// at batchSize or once batchWindow elapses, whichever comes first. Returning nil
// acks the whole batch; this consumer is best-effort, so a decode or insert
// failure is logged and still acked to avoid a stuck offset. Only an
// unrecoverable Kafka read error leaves offsets uncommitted for redelivery.
func (c *Consumer) handleBatch(ctx context.Context, msg kafka.Message, next kafka.NextFunc) error {
	logs := make([]AuditLog, 0, batchSize)
	if log, ok := c.decode(ctx, msg); ok {
		logs = append(logs, log)
	}

	deadline := time.Now().Add(c.batchWindow)
	for len(logs) < batchSize {
		if !time.Now().Before(deadline) {
			break // batch window elapsed → flush what we have
		}
		m, ok, err := next()
		if err != nil {
			return err // unrecoverable read error → don't ack, redeliver
		}
		if !ok {
			break // no more records buffered → flush what we have
		}
		if log, ok := c.decode(ctx, m); ok {
			logs = append(logs, log)
		}
	}

	if len(logs) == 0 {
		return nil // nothing decodable; ack to skip
	}
	if err := c.svc.Insert(ctx, logs); err != nil {
		c.log.Warn(ctx, "audit consumer: insert failed", "count", len(logs), "error", err.Error())
	}
	return nil
}

// decode parses a Kafka record into an AuditLog. The wire format is JSON
// (libs/go/events/auditlog.AuditLog) published by services' audit interceptors.
// A malformed payload is logged and skipped (ok=false) so it doesn't block the
// rest of the batch.
func (c *Consumer) decode(ctx context.Context, msg kafka.Message) (AuditLog, bool) {
	var event auditevent.AuditLog
	if err := json.Unmarshal(msg.Value, &event); err != nil {
		c.log.Error(ctx, "audit consumer: unmarshal failed", err)
		return AuditLog{}, false
	}
	return fromEvent(event), true
}
