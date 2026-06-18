package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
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
