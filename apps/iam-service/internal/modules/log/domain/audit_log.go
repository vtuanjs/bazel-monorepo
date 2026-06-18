package domain

import (
	"encoding/json"
	"time"
)

// AuditLog is the persisted audit record.
type AuditLog struct {
	ID          string
	TraceID     string
	URL         string
	Header      json.RawMessage
	Request     json.RawMessage
	Response    json.RawMessage
	Status      string
	Err         string
	RequestedAt time.Time
	RespondedAt time.Time
	Duration    int64 // milliseconds
	OrgID       string
	UserID      *string // nil when the caller is unauthenticated
	Source      string
}

// AuditLogEvent is the Kafka message payload published by the audit interceptor.
// Keep it additive-only — downstream consumers rely on the JSON field names.
type AuditLogEvent struct {
	ID          string          `json:"id"`
	TraceID     string          `json:"trace_id"`
	URL         string          `json:"url"`
	Header      json.RawMessage `json:"header"`
	Request     json.RawMessage `json:"request"`
	Response    json.RawMessage `json:"response"`
	Status      string          `json:"status"`
	Err         string          `json:"err"`
	RequestedAt time.Time       `json:"requested_at"`
	RespondedAt time.Time       `json:"responded_at"`
	Duration    int64           `json:"duration"`
	OrgID       string          `json:"org_id"`
	UserID      *string         `json:"user_id,omitempty"`
	Source      string          `json:"source"`
}

func (e AuditLogEvent) ToAuditLog() AuditLog {
	return AuditLog{
		ID:          e.ID,
		TraceID:     e.TraceID,
		URL:         e.URL,
		Header:      e.Header,
		Request:     e.Request,
		Response:    e.Response,
		Status:      e.Status,
		Err:         e.Err,
		RequestedAt: e.RequestedAt,
		RespondedAt: e.RespondedAt,
		Duration:    e.Duration,
		OrgID:       e.OrgID,
		UserID:      e.UserID,
		Source:      e.Source,
	}
}
