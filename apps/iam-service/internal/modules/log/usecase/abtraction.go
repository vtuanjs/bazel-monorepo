package usecase

import (
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/log/domain"
)

// command is the write-side usecase for audit logs. It owns no transaction: the
// repository's bulk insert is a single statement, so it delegates straight to
// the repo.
type command struct {
	repo domain.AuditLogRepository
}

func NewCommand(repo domain.AuditLogRepository) *command {
	return &command{repo: repo}
}
