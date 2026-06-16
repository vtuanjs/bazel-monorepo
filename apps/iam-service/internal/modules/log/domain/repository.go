package domain

import "context"

//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock

type AuditLogRepository interface {
	BatchInsertAuditLogs(ctx context.Context, logs []AuditLog) error
}
