package config

import "testing"

func TestLoad_defaults(t *testing.T) {
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if cfg.Port != "8080" {
		t.Errorf("Port = %q, want %q", cfg.Port, "8080")
	}
	if cfg.Env != "local" {
		t.Errorf("Env = %q, want %q", cfg.Env, "local")
	}
	if cfg.LogLevel != "info" {
		t.Errorf("LogLevel = %q, want %q", cfg.LogLevel, "info")
	}
	if cfg.MetricsPort != ":9090" {
		t.Errorf("MetricsPort = %q, want %q", cfg.MetricsPort, ":9090")
	}
}

func TestLoad_envOverride(t *testing.T) {
	t.Setenv("PORT", "9999")
	t.Setenv("ENV", "production")
	t.Setenv("IDENTITY_URL", "http://identity:8081")
	t.Setenv("PAYMENTS_URL", "http://payments:8082")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if cfg.Port != "9999" {
		t.Errorf("Port = %q, want %q", cfg.Port, "9999")
	}
	if cfg.IdentityURL != "http://identity:8081" {
		t.Errorf("IdentityURL = %q, want %q", cfg.IdentityURL, "http://identity:8081")
	}
	if cfg.PaymentsURL != "http://payments:8082" {
		t.Errorf("PaymentsURL = %q, want %q", cfg.PaymentsURL, "http://payments:8082")
	}
}
