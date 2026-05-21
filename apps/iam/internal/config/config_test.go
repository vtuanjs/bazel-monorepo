package config

import "testing"

func TestLoad_defaults(t *testing.T) {
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if cfg.Server.Port != "8083" {
		t.Errorf("Server.Port = %q, want %q", cfg.Server.Port, "8083")
	}
	if cfg.JWT.AccessTTL != "15m" {
		t.Errorf("JWT.AccessTTL = %q, want %q", cfg.JWT.AccessTTL, "15m")
	}
	if cfg.JWT.RefreshTTL != "7d" {
		t.Errorf("JWT.RefreshTTL = %q, want %q", cfg.JWT.RefreshTTL, "7d")
	}
	if cfg.MetricsPort != ":9093" {
		t.Errorf("MetricsPort = %q, want %q", cfg.MetricsPort, ":9093")
	}
}

func TestLoad_envOverride(t *testing.T) {
	t.Setenv("SERVER_PORT", "9999")
	t.Setenv("DATABASE_DSN", "postgres://user:pass@localhost/iam")
	t.Setenv("JWT_SECRET", "supersecret")
	t.Setenv("JWT_ACCESS_TTL", "30m")
	t.Setenv("JWT_REFRESH_TTL", "14d")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if cfg.Server.Port != "9999" {
		t.Errorf("Server.Port = %q, want %q", cfg.Server.Port, "9999")
	}
	if cfg.Database.DSN != "postgres://user:pass@localhost/iam" {
		t.Errorf("Database.DSN = %q, want %q", cfg.Database.DSN, "postgres://user:pass@localhost/iam")
	}
	if cfg.JWT.Secret != "supersecret" {
		t.Errorf("JWT.Secret = %q, want %q", cfg.JWT.Secret, "supersecret")
	}
	if cfg.JWT.AccessTTL != "30m" {
		t.Errorf("JWT.AccessTTL = %q, want %q", cfg.JWT.AccessTTL, "30m")
	}
	if cfg.JWT.RefreshTTL != "14d" {
		t.Errorf("JWT.RefreshTTL = %q, want %q", cfg.JWT.RefreshTTL, "14d")
	}
}
