package middleware

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/logger"
	iamv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/iam/v1"
)

func TestRequestID(t *testing.T) {
	t.Parallel()

	t.Run("generate request ID when header is absent", func(t *testing.T) {
		var ctxID string
		handler := RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctxID = cserver.RequestIDFromCtx(r.Context())
		}))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
		assert.NotEmpty(t, ctxID)
		assert.Equal(t, ctxID, rec.Header().Get(headerRequestID))
	})

	t.Run("propagate existing request ID from header", func(t *testing.T) {
		var ctxID string
		handler := RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctxID = cserver.RequestIDFromCtx(r.Context())
		}))
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set(headerRequestID, "existing-id-123")
		handler.ServeHTTP(rec, req)
		assert.Equal(t, "existing-id-123", ctxID)
		assert.Equal(t, "existing-id-123", rec.Header().Get(headerRequestID))
	})
}

func TestNewRPCLogger(t *testing.T) {
	t.Parallel()

	t.Run("pass through response on success", func(t *testing.T) {
		next := connect.UnaryFunc(func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			return connect.NewResponse(&iamv1.LoginResponse{}), nil
		})
		wrapped := NewRPCLogger(logger.Noop())(next)
		resp, err := wrapped(context.Background(), connect.NewRequest(&iamv1.LoginRequest{Password: "secret"}))
		assert.Nil(t, err)
		assert.NotNil(t, resp)
	})

	t.Run("propagate error from next", func(t *testing.T) {
		next := connect.UnaryFunc(func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			return nil, connect.NewError(connect.CodeInternal, errors.New("boom"))
		})
		wrapped := NewRPCLogger(logger.Noop())(next)
		resp, err := wrapped(context.Background(), connect.NewRequest(&iamv1.LoginRequest{}))
		assert.Nil(t, resp)
		var connectErr *connect.Error
		assert.ErrorAs(t, err, &connectErr)
		assert.Equal(t, connect.CodeInternal, connectErr.Code())
	})
}

func TestMarshalPayload(t *testing.T) {
	t.Parallel()

	t.Run("redact sensitive fields", func(t *testing.T) {
		out := marshalPayload(&iamv1.LoginRequest{Username: "alice", Password: "hunter2"})
		assert.Contains(t, out, `"username":"alice"`)
		assert.Contains(t, out, `"password":"[REDACTED]"`)
		assert.NotContains(t, out, "hunter2")
	})

	t.Run("return null for non-proto value", func(t *testing.T) {
		assert.Equal(t, "null", marshalPayload(nil))
		assert.Equal(t, "null", marshalPayload("not a proto"))
	})
}

func TestMarshalPayloadRawTrim(t *testing.T) {
	t.Parallel()

	t.Run("return null for unmarshalable input", func(t *testing.T) {
		assert.Equal(t, "null", string(marshalPayloadTrim(nil)))
	})

	t.Run("return payload as-is when within 500 chars", func(t *testing.T) {
		req := &iamv1.LoginRequest{Username: "alice", Password: "secret"}
		raw := marshalPayloadTrim(req)
		assert.Less(t, len(raw), maxPayloadChars)
		assert.Contains(t, string(raw), "alice")
	})

	t.Run("truncate payload to 500 chars when too long", func(t *testing.T) {
		long := &iamv1.LoginRequest{Username: string(make([]byte, 600))}
		raw := marshalPayloadTrim(long)
		// result is a JSON string: quoted + "..." suffix
		var s string
		assert.NoError(t, json.Unmarshal(raw, &s))
		assert.LessOrEqual(t, len(s), maxPayloadChars+3) // +3 for "..."
		assert.True(t, strings.HasSuffix(s, "..."))
	})
}

func TestRedact(t *testing.T) {
	t.Parallel()

	t.Run("redact nested and array values", func(t *testing.T) {
		payload := map[string]any{
			"username": "bob",
			"token":    "abc",
			"nested":   map[string]any{"password": "p"},
			"list":     []any{map[string]any{"secret": "s"}},
		}
		redact(payload)
		assert.Equal(t, "bob", payload["username"])
		assert.Equal(t, "[REDACTED]", payload["token"])
		assert.Equal(t, "[REDACTED]", payload["nested"].(map[string]any)["password"])
		assert.Equal(t, "[REDACTED]", payload["list"].([]any)[0].(map[string]any)["secret"])
	})
}
