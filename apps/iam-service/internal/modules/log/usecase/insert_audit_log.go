package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/log/domain"
)

// InsertAuditLog persists a batch of audit log records in a single round-trip.
// An empty batch is a no-op.
func (c *command) InsertAuditLog(ctx context.Context, logs []domain.AuditLog) error {
	return c.repo.BatchInsertAuditLogs(ctx, logs)
}
