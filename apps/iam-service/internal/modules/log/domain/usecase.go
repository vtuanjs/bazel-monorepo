package domain

import "context"

//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock

// AuditLogCommandPort is the write side of the audit log module. The transport
// consumer depends on it to persist decoded records (in batches).
type AuditLogCommandPort interface {
	InsertAuditLog(ctx context.Context, logs []AuditLog) error
}
