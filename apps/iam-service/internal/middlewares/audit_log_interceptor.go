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
	"github.com/vtuanjsorg/monorepo/libs/go/topic"
	auditv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/audit/v1"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// sensitiveFields are request/response payload keys whose values are replaced
// with "[REDACTED]" before logging. IAM payloads carry credentials and tokens
// that must never reach the logs.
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

// sensitiveRequestHeaders are dropped before storing request metadata so that
// credentials and session tokens never reach the audit log.
var sensitiveRequestHeaders = map[string]struct{}{
	"authorization": {},
	"cookie":        {},
	"set-cookie":    {},
	"x-api-key":     {},
}

// NewAuditLogger returns a ConnectRPC unary interceptor that publishes an
// audit.v1.AuditLog to Kafka for every call. source identifies the originating
// service (e.g. "iam"). Sensitive header keys and payload fields are redacted
// before publishing. A nil publisher is a no-op.
func NewAuditLogger(publisher kafka.Publisher, source string, log logger.Logger) connect.UnaryInterceptorFunc {
	return connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			requestedAt := time.Now().UTC()

			res, err := next(ctx, req)

			if cserver.UserIDFromCtx(ctx) == "" {
				// Don't log unauthenticated calls, which are mostly Login/Refresh and would
				// add noise without much value since they have no user/org context. This also
				// avoids logging failed auth attempts with sensitive request data (e.g. IP
				// address, user agent) but no user ID.
				return res, err
			}

			respondedAt := time.Now().UTC()
			event := buildAuditEvent(ctx, req, res, err, requestedAt, respondedAt, source)

			// Persist the full audit record to the log file as a single JSON blob so
			// it can be grepped/re-ingested straight from logs/app.log (gated by
			// LOG_PERSISTENCE/LOG_FILE_LEVEL). This is independent of the Kafka path
			// below, so the audit pipeline can be dropped later without losing data.
			if jsonPayload, jsonErr := protojson.Marshal(event); jsonErr == nil {
				log.Info(ctx, "audit log", "audit", json.RawMessage(jsonPayload))
			}

			if publisher != nil {
				// The wire format is binary protobuf (audit.v1.AuditLog); the
				// audit-log-service consumer decodes it with proto.Unmarshal.
				payload, marshalErr := proto.Marshal(event)
				if marshalErr != nil {
					log.Error(ctx, "audit interceptor: marshal event", marshalErr)
					return res, err
				}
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
) *auditv1.AuditLog {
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

	return &auditv1.AuditLog{
		Id:      idutil.Uuidv7(),
		TraceId: cserver.RequestIDFromCtx(ctx),
		Url:     req.Spec().Procedure,
		Header:  string(safeHeaders(req.Header())),
		Request: string(marshalPayload(req.Any())),
		// UserId is empty for unauthenticated calls (e.g. Login/Refresh); the
		// consumer treats the empty string as "no user".
		Response:    string(marshalPayload(responseMsg)),
		Status:      status,
		Err:         errText,
		RequestedAt: timestamppb.New(requestedAt),
		RespondedAt: timestamppb.New(respondedAt),
		Duration:    respondedAt.Sub(requestedAt).Milliseconds(),
		OrgId:       cserver.OrgIDFromCtx(ctx),
		UserId:      cserver.UserIDFromCtx(ctx),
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

func publishAuditLog(ctx context.Context, publisher kafka.Publisher, payload []byte, log logger.Logger) {
	// Detach from the request context: it is canceled as soon as the response is
	// flushed, which would abort the publish with "context canceled" and drop the
	// audit record. WithoutCancel keeps the propagated header values (user/org/
	// request id) while severing the cancellation signal.
	ctx = context.WithoutCancel(ctx)

	if err := publisher.Publish(ctx, kafka.PublishMessage{
		Topic: topic.Audit,
		Value: payload,
	}); err != nil {
		log.Error(ctx, "audit interceptor: publish event", err)
	}
}

// marshalPayload renders a proto message as JSON with sensitive fields redacted.
// It returns json.RawMessage so the logger emits it as a nested JSON object
// (e.g. "response":{...}) rather than an escaped JSON string. It always returns
// valid JSON — logging must not break the request, so every failure path falls
// back to `null`.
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
