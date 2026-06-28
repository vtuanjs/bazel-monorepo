// Package auditlog holds the audit-log-service's only domain: receiving audit
// records (over Kafka or RPC) and persisting them. It is deliberately flat —
// store (DB), service (orchestration), consumer/handler (ingestion) — with no
// separate domain/usecase/repository layering.
package auditlog

import (
	"encoding/json"
	"time"

	auditevent "github.com/vtuanjsorg/monorepo/libs/go/events/auditlog"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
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

// fromEvent converts an audit event consumed from Kafka into the persisted
// record. header/request/response arrive as nested JSON (json.RawMessage) and
// are stored verbatim.
func fromEvent(e auditevent.AuditLog) AuditLog {
	var userID *string
	if e.UserID != "" {
		userID = &e.UserID
	}
	return AuditLog{
		ID:          val.OrNewID(e.ID),
		TraceID:     e.TraceID,
		URL:         e.URL,
		Header:      e.Header,
		Request:     e.Request,
		Response:    e.Response,
		Status:      e.Status,
		Err:         e.Err,
		RequestedAt: val.TimeOrNow(e.RequestedAt),
		RespondedAt: val.TimeOrNow(e.RespondedAt),
		Duration:    e.Duration,
		OrgID:       e.OrgID,
		UserID:      userID,
		Source:      e.Source,
	}
}

// fromProto converts an incoming proto record from the gRPC CreateAuditLogs RPC
// into the persisted record. header/request/response arrive as
// google.protobuf.Struct and are stored as the JSON they encode.
func fromProto(p *auditv1.AuditLog) AuditLog {
	var userID *string
	if v := p.GetUserId(); v != "" {
		userID = &v
	}
	return AuditLog{
		ID:          val.OrNewID(p.GetId()),
		TraceID:     p.GetTraceId(),
		URL:         p.GetUrl(),
		Header:      val.StructToJSON(p.GetHeader()),
		Request:     val.StructToJSON(p.GetRequest()),
		Response:    val.StructToJSON(p.GetResponse()),
		Status:      p.GetStatus(),
		Err:         p.GetErr(),
		RequestedAt: val.TimeOrNow(p.GetRequestedAt().AsTime()),
		RespondedAt: val.TimeOrNow(p.GetRespondedAt().AsTime()),
		Duration:    p.GetDuration(),
		OrgID:       p.GetOrgId(),
		UserID:      userID,
		Source:      p.GetSource(),
	}
}
