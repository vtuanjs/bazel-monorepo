package middleware

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"github.com/vtuanjsorg/monorepo/apps/iam-service/internal/constants"
	logdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/log/domain"
	cserver "github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/kafka"
)

// sensitiveRequestHeaders are dropped before storing request metadata so that
// credentials and session tokens never reach the audit log.
var sensitiveRequestHeaders = map[string]struct{}{
	"authorization": {},
	"cookie":        {},
	"set-cookie":    {},
	"x-api-key":     {},
}

// NewAuditLogger returns a ConnectRPC unary interceptor that publishes an
// AuditLogEvent to Kafka for every call. source identifies the originating
// service (e.g. "iam"). Sensitive header keys and payload fields are redacted
// before publishing. A nil publisher is a no-op.
func NewAuditLogger(publisher kafka.Publisher, source string) connect.UnaryInterceptorFunc {
	return connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			requestedAt := time.Now().UTC()

			res, err := next(ctx, req)

			if publisher == nil {
				return res, err
			}

			respondedAt := time.Now().UTC()
			publishAuditLog(ctx, publisher, buildAuditEvent(ctx, req, res, err, requestedAt, respondedAt, source))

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
) logdomain.AuditLogEvent {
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

	return logdomain.AuditLogEvent{
		ID:          uuid.NewString(),
		TraceID:     cserver.RequestIDFromCtx(ctx),
		URL:         req.Spec().Procedure,
		Header:      safeHeaders(req.Header()),
		Request:     marshalPayloadRaw(req.Any()),
		Response:    marshalPayloadRaw(responseMsg),
		Status:      status,
		Err:         errText,
		RequestedAt: requestedAt,
		RespondedAt: respondedAt,
		Duration:    respondedAt.Sub(requestedAt).Milliseconds(),
		OrgID:       cserver.OrgIDFromCtx(ctx),
		Source:      source,
	}
}

// safeHeaders converts HTTP headers to a JSON object.
// Auth/session headers (sensitiveRequestHeaders) are dropped entirely.
// Headers whose key matches sensitiveFields (passwords, tokens, secrets) have
// their value replaced with "[REDACTED]".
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

// marshalPayloadRaw delegates to marshalPayload (same package) and returns a
// valid json.RawMessage, guaranteeing the result is storable as JSONB.
func marshalPayloadRaw(msg any) json.RawMessage {
	s := marshalPayload(msg)
	if s == "<unmarshalable>" {
		return json.RawMessage(`null`)
	}
	return json.RawMessage(s)
}

func publishAuditLog(ctx context.Context, publisher kafka.Publisher, event logdomain.AuditLogEvent) {
	payload, err := json.Marshal(event)
	if err != nil {
		slog.Error("audit interceptor: marshal event", "err", err)
		return
	}
	if err := publisher.Publish(ctx, kafka.Message{
		Topic: constants.TopicAuditLog,
		Key:   []byte(event.ID),
		Value: payload,
	}); err != nil {
		slog.Error("audit interceptor: publish event", "err", err)
	}
}
