package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCORS(t *testing.T) {
	t.Parallel()

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })

	t.Run("allow all origins when wildcard is configured", func(t *testing.T) {
		handler := CORS("*")(next)
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Origin", "https://example.com")
		handler.ServeHTTP(rec, req)
		assert.Equal(t, "*", rec.Header().Get("Access-Control-Allow-Origin"))
	})

	t.Run("set specific origin when it is in the allowed list", func(t *testing.T) {
		handler := CORS("https://allowed.com")(next)
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Origin", "https://allowed.com")
		handler.ServeHTTP(rec, req)
		assert.Equal(t, "https://allowed.com", rec.Header().Get("Access-Control-Allow-Origin"))
	})

	t.Run("not set origin header when origin is not allowed", func(t *testing.T) {
		handler := CORS("https://allowed.com")(next)
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Origin", "https://evil.com")
		handler.ServeHTTP(rec, req)
		assert.Empty(t, rec.Header().Get("Access-Control-Allow-Origin"))
	})

	t.Run("return 204 for OPTIONS preflight", func(t *testing.T) {
		handler := CORS("*")(next)
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodOptions, "/", nil)
		req.Header.Set("Origin", "https://example.com")
		handler.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusNoContent, rec.Code)
	})

	t.Run("allow Connect protocol headers in preflight", func(t *testing.T) {
		handler := CORS("*")(next)
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodOptions, "/", nil)
		req.Header.Set("Origin", "https://example.com")
		handler.ServeHTTP(rec, req)
		allowed := rec.Header().Get("Access-Control-Allow-Headers")
		assert.Contains(t, allowed, "Connect-Protocol-Version")
		assert.Contains(t, allowed, "Connect-Timeout-Ms")
	})

	t.Run("pass through when no Origin header", func(t *testing.T) {
		handler := CORS("*")(next)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Empty(t, rec.Header().Get("Access-Control-Allow-Origin"))
	})
}
