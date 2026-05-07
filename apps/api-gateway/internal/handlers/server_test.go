package handlers_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/vtuanjsorg/apps/api-gateway/internal/config"
	"github.com/vtuanjsorg/apps/api-gateway/internal/handlers"
)

func newTestServer() *handlers.Server {
	cfg := &config.Config{
		ServiceName: "api-gateway",
		Port:        "8080",
	}
	return handlers.NewServer(cfg)
}

func TestHealthEndpoint(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rr := httptest.NewRecorder()
	srv.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rr.Code)
	}
}

func TestReadyEndpoint(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodGet, "/ready", nil)
	rr := httptest.NewRecorder()
	srv.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rr.Code)
	}
}
