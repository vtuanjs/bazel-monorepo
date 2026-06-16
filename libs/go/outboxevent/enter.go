//go:generate mockgen -source=enter.go -destination=./mock/enter.go -package=mock
package outboxevent

import (
	"context"

	"github.com/vtuanjsorg/monorepo/libs/go/database"
)

type OutboxEventInsert struct {
	// Kafka partition key — nil = no ordering (null key, round-robin partition).
	// If you want to guarantee the order of events for a specific entity, you can use the entity id as partition key.
	// Eg: user id, order id...
	AggregateID *string

	// Topic name
	AggregateType string

	// Event payload. Must be a JSON-serializable struct.
	Payload any

	// Optional. Event type, e.g. "UserCreated", "OrderPlaced", etc.
	// This field is used for event driven design
	EventType string
}

type OutboxEvents interface {
	Insert(ctx context.Context, db database.DBTX, input OutboxEventInsert) error
}
