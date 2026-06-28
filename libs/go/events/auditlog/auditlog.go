// Package auditlog defines the audit log event published to the shared audit
// topic (TopicAuditLog) by services' audit interceptors and consumed by the
// audit-log-service. It is the JSON wire contract for that topic: a plain
// struct rather than a proto message, so records are human-readable in Kafka UI
// and header/request/response stay nested JSON objects instead of escaped
// strings. The gRPC CreateAuditLogs path uses audit.v1.AuditLog instead.
package auditlog

import (
	"encoding/json"
	"time"
)

// AuditLog is a single audit record. Header, Request and Response carry JSON
// objects as json.RawMessage so they serialize inline (nested) rather than as
// escaped strings. Fields use snake_case JSON tags.
type AuditLog struct {
	ID          string          `json:"id"`
	TraceID     string          `json:"trace_id"`
	URL         string          `json:"url"`
	Header      json.RawMessage `json:"header,omitempty"`
	Request     json.RawMessage `json:"request,omitempty"`
	Response    json.RawMessage `json:"response,omitempty"`
	Status      string          `json:"status"`
	Err         string          `json:"err,omitempty"`
	RequestedAt time.Time       `json:"requested_at"`
	RespondedAt time.Time       `json:"responded_at"`
	Duration    int64           `json:"duration"` // milliseconds
	OrgID       string          `json:"org_id,omitempty"`
	UserID      string          `json:"user_id,omitempty"` // empty when the caller is unauthenticated
	Source      string          `json:"source"`
}
