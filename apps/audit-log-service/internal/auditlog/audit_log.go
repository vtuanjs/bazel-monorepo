// Package auditlog holds the audit-log-service's only domain: receiving audit
// records (over Kafka or RPC) and persisting them. It is deliberately flat —
// store (DB), service (orchestration), consumer/handler (ingestion) — with no
// separate domain/usecase/repository layering.
package auditlog

import (
	"encoding/json"
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
	auditv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/audit/v1"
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

// fromProto converts an incoming proto record — from either the Kafka consumer
// or the RPC handler — into the persisted record.
func fromProto(p *auditv1.AuditLog) AuditLog {
	var userID *string
	if v := p.GetUserId(); v != "" {
		userID = &v
	}
	return AuditLog{
		ID:          orNewID(p.GetId()),
		TraceID:     p.GetTraceId(),
		URL:         p.GetUrl(),
		Header:      json.RawMessage(p.GetHeader()),
		Request:     json.RawMessage(p.GetRequest()),
		Response:    json.RawMessage(p.GetResponse()),
		Status:      p.GetStatus(),
		Err:         p.GetErr(),
		RequestedAt: tsOrZero(p.GetRequestedAt().AsTime(), p.GetRequestedAt() != nil),
		RespondedAt: tsOrZero(p.GetRespondedAt().AsTime(), p.GetRespondedAt() != nil),
		Duration:    p.GetDuration(),
		OrgID:       p.GetOrgId(),
		UserID:      userID,
		Source:      p.GetSource(),
	}
}

// orNewID returns id, or a fresh UUIDv7 when the caller didn't supply one, so
// every record has a primary key regardless of source.
func orNewID(id string) string {
	if id == "" {
		return idutil.Uuidv7()
	}
	return id
}

// tsOrZero returns t when the proto timestamp was set, else the current UTC
// time, so the NOT NULL requested_at/responded_at columns always have a value.
func tsOrZero(t time.Time, set bool) time.Time {
	if set {
		return t.UTC()
	}
	return time.Now().UTC()
}
