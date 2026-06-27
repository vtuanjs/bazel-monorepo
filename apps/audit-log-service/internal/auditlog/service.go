package auditlog

import (
	"context"

	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/logger"
)

// Service is the single write-side entry point for audit logs, shared by both
// ingestion paths (Kafka consumer and RPC handler). It owns no transaction: the
// store's bulk insert is one statement, so it delegates straight through.
type Service struct {
	store *store
	log   logger.Logger
}

func NewService(db database.DB, log logger.Logger) *Service {
	return &Service{store: newStore(db), log: log}
}

// Insert persists a batch of audit records in a single round-trip. An empty
// batch is a no-op.
func (s *Service) Insert(ctx context.Context, logs []AuditLog) error {
	return s.store.batchInsert(ctx, logs)
}
