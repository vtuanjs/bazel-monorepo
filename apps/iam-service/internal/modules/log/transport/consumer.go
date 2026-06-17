package transport

import (
	"context"
	"encoding/json"
	"time"

	"github.com/vtuanjsorg/monorepo/apps/iam-service/internal/constants"
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/log/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/kafka"
	"github.com/vtuanjsorg/monorepo/libs/go/logger"
)

// batchSize caps how many records a single handler invocation accumulates
// before flushing to the database.
const batchSize = 100

// batchWindow caps how long a single handler invocation spends accumulating
// records before flushing, so a steady stream is persisted at least every
// batchWindow instead of being held back while filling toward batchSize.
const batchWindow = 2 * time.Second

// userRegisteredEvent is the consumer's view of the iam.user.registered
// contract. It is declared locally so the log module doesn't import the user
// module's domain (cross-module imports are forbidden — only the topic name and
// JSON shape are shared).
type userRegisteredEvent struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Name   string `json:"name"`
}

// Consumer subscribes to the audit log Kafka topic, decodes each record, and
// persists them in batches via the usecase command. It owns all Kafka-specific
// concerns; the usecase layer only sees domain types.
type Consumer struct {
	cmd         domain.AuditLogCommandPort
	subscriber  kafka.Subscriber
	log         logger.Logger
	batchWindow time.Duration
}

func NewConsumer(cmd domain.AuditLogCommandPort, subscriber kafka.Subscriber, log logger.Logger) *Consumer {
	return &Consumer{cmd: cmd, subscriber: subscriber, log: log, batchWindow: batchWindow}
}

// Run declares the module's subscriptions and hands them to the kafka runner,
// which fans them out across goroutines with isolated, backoff-retried
// re-subscription and blocks until ctx is cancelled.
func (c *Consumer) Run(ctx context.Context) error {
	return kafka.RunSubscriptions(ctx, c.subscriber, []kafka.Subscription{
		{
			// Batch handler: not retried (NextFunc isn't replayable) — relies on
			// Kafka redelivery and best-effort ack.
			Config:  kafka.SubscribeConfig{Topic: constants.TopicAuditLog, GroupID: constants.GroupIDLogConsumer},
			Handler: c.handleBatch,
		},
		{
			// Single-message handler: safe to retry.
			Config:  kafka.SubscribeConfig{Topic: constants.TopicUserRegistered, GroupID: constants.GroupIDLogConsumer},
			Handler: c.handleUserRegistered,
			Options: kafka.SubscriptionOptions{
				MaxAttempts:  3,
				AttemptDelay: time.Second,
			},
		},
	})
}

// handleUserRegistered processes one user-registered event. It does not batch
// (ignores next) and returns nil so the offset is auto-acked; an undecodable
// payload is skipped (and acked) to avoid a redelivery loop.
func (c *Consumer) handleUserRegistered(ctx context.Context, msg kafka.Message, _ kafka.NextFunc) error {
	var event userRegisteredEvent
	if err := json.Unmarshal(msg.Value, &event); err != nil {
		c.log.Error(ctx, "log consumer: unmarshal user registered failed", err)
		return nil
	}

	c.log.Info(ctx, "user register processed", "user_id", event.UserID, "email", event.Email)
	return nil
}

// handleBatch accumulates up to batchSize records — the first message plus any
// further records pulled via next — then persists them in one insert. It stops
// accumulating once batchSize is reached or the batchWindow elapses, whichever
// comes first, so a steady stream is flushed at least every batchWindow.
// Returning nil acks the whole batch (its offset and every earlier one); the
// consumer is best-effort, so a decode or insert failure is logged and still
// acked to avoid a stuck offset. Only an unrecoverable Kafka read error leaves
// offsets uncommitted for redelivery.
func (c *Consumer) handleBatch(ctx context.Context, msg kafka.Message, next kafka.NextFunc) error {
	logs := make([]domain.AuditLog, 0, batchSize)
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
		return nil // nothing decodable in this batch; ack to skip
	}
	if err := c.cmd.InsertAuditLog(ctx, logs); err != nil {
		// Best-effort: stuck offsets cause more harm than occasional duplicates
		// on restart, so ack anyway.
		c.log.Warn(ctx, "audit consumer: insert failed", "count", len(logs), "error", err.Error())
	}
	return nil
}

// decode parses a Kafka record into a domain.AuditLog. A malformed payload is
// logged and skipped (ok=false) so it doesn't block the rest of the batch.
func (c *Consumer) decode(ctx context.Context, msg kafka.Message) (domain.AuditLog, bool) {
	var event domain.AuditLogEvent
	if err := json.Unmarshal(msg.Value, &event); err != nil {
		c.log.Error(ctx, "audit consumer: unmarshal failed", err)
		return domain.AuditLog{}, false
	}
	return event.ToAuditLog(), true
}
