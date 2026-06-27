package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"connectrpc.com/connect"
	cserver "github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
	"github.com/vtuanjsorg/monorepo/libs/go/kafka"
	"github.com/vtuanjsorg/monorepo/libs/go/logger"
)

// sensitiveRequestHeaders are dropped before storing request metadata so that
// credentials and session tokens never reach the audit log.
var sensitiveRequestHeaders = map[string]struct{}{
	"authorization": {},
	"cookie":        {},
	"set-cookie":    {},
	"x-api-key":     {},
}

// auditLogTopic is the Kafka topic for audit log events.
const auditLogTopic = "wms.audit_log"

// auditLogEvent is the Kafka message payload published by the audit interceptor.
// Keep it additive-only — downstream consumers rely on the JSON field names.
type auditLogEvent struct {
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

// NewAuditLogger returns a ConnectRPC unary interceptor that publishes an
// auditLogEvent to Kafka for every call. source identifies the originating
// service (e.g. "wms"). Sensitive header keys and payload fields are redacted
// before publishing. A nil publisher is a no-op.
func NewAuditLogger(publisher kafka.Publisher, source string, log logger.Logger) connect.UnaryInterceptorFunc {
	return connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			requestedAt := time.Now().UTC()

			res, err := next(ctx, req)

			if publisher == nil {
				return res, err
			}

			if cserver.UserIDFromCtx(ctx) == "" {
				return res, err
			}

			respondedAt := time.Now().UTC()
			publishAuditLog(ctx, publisher, buildAuditEvent(ctx, req, res, err, requestedAt, respondedAt, source), log)

			return res, err
		}
	})
}

func buildAuditEvent(
	ctx context.Context,
	req connect.AnyRequest,
	res connect.AnyResponse,
	callErr error,
	requestedAt, respondedAt time.Time,
	source string,
) auditLogEvent {
	status := "OK"
	errText := ""
	if callErr != nil {
		status = connect.CodeOf(callErr).String()
		errText = callErr.Error()
	}

	var responseMsg any
	if res != nil {
		responseMsg = res.Any()
	}

	var userID *string
	if id := cserver.UserIDFromCtx(ctx); id != "" {
		userID = &id
	}

	return auditLogEvent{
		ID:          idutil.Uuidv7(),
		TraceID:     cserver.RequestIDFromCtx(ctx),
		URL:         req.Spec().Procedure,
		Header:      safeHeaders(req.Header()),
		Request:     marshalPayload(req.Any()),
		Response:    marshalPayload(responseMsg),
		Status:      status,
		Err:         errText,
		RequestedAt: requestedAt,
		RespondedAt: respondedAt,
		Duration:    respondedAt.Sub(requestedAt).Milliseconds(),
		OrgID:       cserver.OrgIDFromCtx(ctx),
		UserID:      userID,
		Source:      source,
	}
}

// safeHeaders converts HTTP headers to a JSON object, dropping sensitive headers.
func safeHeaders(h http.Header) json.RawMessage {
	safe := make(map[string]string, len(h))
	for k, v := range h {
		if _, skip := sensitiveRequestHeaders[strings.ToLower(k)]; skip {
			continue
		}
		if len(v) == 0 {
			continue
		}
		if _, sensitive := sensitiveFields[k]; sensitive {
			safe[k] = "[REDACTED]"
		} else {
			safe[k] = v[0]
		}
	}
	raw, err := json.Marshal(safe)
	if err != nil {
		return json.RawMessage("{}")
	}
	return raw
}

func publishAuditLog(ctx context.Context, publisher kafka.Publisher, event auditLogEvent, log logger.Logger) {
	ctx = context.WithoutCancel(ctx)

	payload, err := json.Marshal(event)
	if err != nil {
		log.Error(ctx, "audit interceptor: marshal event", err)
		return
	}
	if err := publisher.Publish(ctx, kafka.PublishMessage{
		Topic: auditLogTopic,
		Value: payload,
	}); err != nil {
		log.Error(ctx, "audit interceptor: publish event", err)
	}
}
