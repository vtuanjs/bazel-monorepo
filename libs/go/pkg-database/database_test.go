package database

import (
	"testing"
)

func TestLoadConfig(t *testing.T) {
	cfg := LoadConfig()
	if cfg.URL == "" {
		t.Error("expected non-empty DB_URL")
	}
}
