package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"connectrpc.com/connect"
	cserver "github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
	"github.com/vtuanjsorg/monorepo/libs/go/logger"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

const headerRequestID = "X-Request-Id"

// RequestID propagates an existing X-Request-Id header or generates a new UUID,
// writes it back to the response, and stores it in the request context.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(headerRequestID)
		if id == "" {
			id = idutil.Uuidv7()
		}
		w.Header().Set(headerRequestID, id)
		ctx := cserver.SetRequestID(r.Context(), id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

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

// NewRPCLogger returns a ConnectRPC unary interceptor that logs a single line
// per call: the procedure, request payload (input), and either the response
// payload (output) or the error code, tagged with the request ID and duration.
// Sensitive payload fields (passwords, tokens, secrets) are redacted before
// logging. Authorization headers are never logged.
func NewRPCLogger(log logger.Logger) connect.UnaryInterceptorFunc {
	return connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			start := time.Now()
			reqID := cserver.RequestIDFromCtx(ctx)
			procedure := req.Spec().Procedure

			res, err := next(ctx, req)
			elapsed := time.Since(start)

			if err != nil {
				log.Warn(ctx, "rpc",
					"request_id", reqID,
					"procedure", procedure,
					"input", marshalPayload(req.Any()),
					"code", connect.CodeOf(err).String(),
					"error", err.Error(),
					"duration_ms", elapsed.Milliseconds(),
				)
				return nil, err
			}

			var out any
			if res != nil {
				out = res.Any()
			}
			log.Info(ctx, "rpc",
				"request_id", reqID,
				"procedure", procedure,
				"input", marshalPayload(req.Any()),
				"output", marshalPayload(out),
				"duration_ms", elapsed.Milliseconds(),
			)
			return res, nil
		}
	})
}

// marshalPayload renders a proto message as JSON with sensitive fields redacted.
// It returns json.RawMessage so the logger emits it as a nested JSON object
// (e.g. "output":{...}) rather than an escaped JSON string. It always returns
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
