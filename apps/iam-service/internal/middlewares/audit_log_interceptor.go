package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"connectrpc.com/connect"
	"github.com/vtuanjsorg/monorepo/apps/iam-service/internal/constants"
	logdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/log/domain"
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

// NewAuditLogger returns a ConnectRPC unary interceptor that publishes an
// AuditLogEvent to Kafka for every call. source identifies the originating
// service (e.g. "iam"). Sensitive header keys and payload fields are redacted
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
				// Don't log unauthenticated calls, which are mostly Login/Refresh and would
				// add noise without much value since they have no user/org context. This also
				// avoids logging failed auth attempts with sensitive request data (e.g. IP
				// address, user agent) but no user ID.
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

	// userID is absent for unauthenticated calls (e.g. Login/Refresh); store NULL
	// rather than an empty string so the column distinguishes "no user" cleanly.
	var userID *string
	if id := cserver.UserIDFromCtx(ctx); id != "" {
		userID = &id
	}

	return logdomain.AuditLogEvent{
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

func publishAuditLog(ctx context.Context, publisher kafka.Publisher, event logdomain.AuditLogEvent, log logger.Logger) {
	// Detach from the request context: it is canceled as soon as the response is
	// flushed, which would abort the publish with "context canceled" and drop the
	// audit record. WithoutCancel keeps the propagated header values (user/org/
	// request id) while severing the cancellation signal.
	ctx = context.WithoutCancel(ctx)

	payload, err := json.Marshal(event)
	if err != nil {
		log.Error(ctx, "audit interceptor: marshal event", err)
		return
	}
	if err := publisher.Publish(ctx, kafka.PublishMessage{
		Topic: constants.TopicAuditLog,
		Value: payload,
	}); err != nil {
		log.Error(ctx, "audit interceptor: publish event", err)
	}
}
