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
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// sensitiveRequestHeaders are dropped before storing request metadata so that
// credentials and session tokens never reach the audit log.
var sensitiveRequestHeaders = map[string]struct{}{
	"authorization": {},
	"cookie":        {},
	"set-cookie":    {},
	"x-api-key":     {},
}

// sensitiveFields are request/response payload keys whose values are replaced
// with "[REDACTED]" before logging.
var sensitiveFields = map[string]struct{}{
	"password":     {},
	"oldPassword":  {},
	"newPassword":  {},
	"old_password": {},
	"new_password": {},
	"token":        {},
	"accessToken":  {},
	"refreshToken": {},
	"access_token": {},
	"secret":       {},
	"secretKey":    {},
	"secret_key":   {},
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

			if cserver.UserIDFromCtx(ctx) == "" {
				return res, err
			}

			respondedAt := time.Now().UTC()
			event := buildAuditEvent(ctx, req, res, err, requestedAt, respondedAt, source)

			payload, marshalErr := json.Marshal(event)
			if marshalErr != nil {
				log.Error(ctx, "audit interceptor: marshal event", marshalErr)
				return res, err
			}

			// Persist the full audit record to the log file as a single JSON blob so
			// it can be grepped/re-ingested straight from logs/app.log (gated by
			// LOG_PERSISTENCE/LOG_FILE_LEVEL). This is independent of the Kafka path
			// below, so the audit pipeline can be dropped later without losing data.
			log.Info(ctx, "audit log", "audit", json.RawMessage(payload))

			if publisher != nil {
				publishAuditLog(ctx, publisher, payload, log)
			}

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

func publishAuditLog(ctx context.Context, publisher kafka.Publisher, payload []byte, log logger.Logger) {
	ctx = context.WithoutCancel(ctx)

	if err := publisher.Publish(ctx, kafka.PublishMessage{
		Topic: auditLogTopic,
		Value: payload,
	}); err != nil {
		log.Error(ctx, "audit interceptor: publish event", err)
	}
}

// marshalPayload renders a proto message as JSON with sensitive fields redacted.
// It returns json.RawMessage so the logger emits it as a nested JSON object
// rather than an escaped JSON string. It always returns valid JSON.
func marshalPayload(msg any) json.RawMessage {
	pm, ok := msg.(proto.Message)
	if !ok || pm == nil {
		return json.RawMessage("null")
	}

	raw, err := protojson.Marshal(pm)
	if err != nil {
		return json.RawMessage("null")
	}

	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return raw
	}
	redact(decoded)

	out, err := json.Marshal(decoded)
	if err != nil {
		return json.RawMessage("null")
	}
	return out
}

// redact walks a decoded JSON payload and replaces sensitive field values with
// "[REDACTED]", recursing into nested objects and arrays.
func redact(v map[string]any) {
	for k, val := range v {
		if _, sensitive := sensitiveFields[k]; sensitive {
			v[k] = "[REDACTED]"
			continue
		}
		switch child := val.(type) {
		case map[string]any:
			redact(child)
		case []any:
			for _, item := range child {
				if obj, ok := item.(map[string]any); ok {
					redact(obj)
				}
			}
		}
	}
}
