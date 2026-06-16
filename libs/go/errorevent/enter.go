//go:generate mockgen -source=enter.go -destination=./mock/enter.go -package=mock
package errorevent

import (
	"context"
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/database"
)

type ProcessingEventSaveInput struct {
	ID           string
	TraceID      string
	Topic        string
	Payload      []byte
	Err          string
	AttemptCount int
	Status       string
	UpdatedAt    time.Time
}
type ProcessingEvent interface {
	Save(ctx context.Context, db database.DBTX, input ProcessingEventSaveInput)
}
