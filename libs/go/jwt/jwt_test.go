package jwt_test

import (
	"testing"
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/jwt"
)

func TestNewConfig(t *testing.T) {
	t.Parallel()

	t.Run("parses valid durations", func(t *testing.T) {
		cfg, err := jwt.NewConfig("secret", "15m", "168h")
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if string(cfg.Secret) != "secret" {
			t.Errorf("Secret = %q, want secret", cfg.Secret)
		}
		if cfg.AccessTTL != 15*time.Minute {
			t.Errorf("AccessTTL = %v, want 15m", cfg.AccessTTL)
		}
		if cfg.RefreshTTL != 168*time.Hour {
			t.Errorf("RefreshTTL = %v, want 168h", cfg.RefreshTTL)
		}
	})

	t.Run("returns error for invalid access TTL", func(t *testing.T) {
		_, err := jwt.NewConfig("secret", "bad-duration", "7d")
		if err == nil {
			t.Fatal("expected error for invalid accessTTL")
		}
	})

	t.Run("returns error for invalid refresh TTL", func(t *testing.T) {
		_, err := jwt.NewConfig("secret", "15m", "bad-duration")
		if err == nil {
			t.Fatal("expected error for invalid refreshTTL")
		}
	})
}


func TestGenerateAccessToken(t *testing.T) {
	t.Parallel()

	cfg, _ := jwt.NewConfig("test-secret", "15m", "168h")

	t.Run("returns non-empty token and JTI", func(t *testing.T) {
		tok, err := jwt.GenerateAccessToken(cfg, "user-1", []string{"admin"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if tok.Token == "" {
			t.Error("expected non-empty Token")
		}
		if tok.JTI == "" {
			t.Error("expected non-empty JTI")
		}
	})

	t.Run("ExpiresAt is in the future", func(t *testing.T) {
		tok, _ := jwt.GenerateAccessToken(cfg, "user-1", nil)
		if !tok.ExpiresAt.After(time.Now()) {
			t.Error("expected ExpiresAt to be in the future")
		}
	})
}

func TestGenerateRefreshToken(t *testing.T) {
	t.Parallel()

	cfg, _ := jwt.NewConfig("test-secret", "15m", "168h")

	t.Run("returns non-empty token and JTI", func(t *testing.T) {
		tok, err := jwt.GenerateRefreshToken(cfg, "user-1")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if tok.Token == "" {
			t.Error("expected non-empty Token")
		}
		if tok.JTI == "" {
			t.Error("expected non-empty JTI")
		}
	})

	t.Run("refresh token has longer TTL than access token", func(t *testing.T) {
		access, _ := jwt.GenerateAccessToken(cfg, "user-1", nil)
		refresh, _ := jwt.GenerateRefreshToken(cfg, "user-1")
		if !refresh.ExpiresAt.After(access.ExpiresAt) {
			t.Error("expected refresh token to expire after access token")
		}
	})
}

func TestParseJTI(t *testing.T) {
	t.Parallel()

	secret := []byte("test-secret")
	cfg := jwt.Config{
		Secret:     secret,
		AccessTTL:  15 * time.Minute,
		RefreshTTL: 7 * 24 * time.Hour,
	}

	t.Run("round-trip access token returns correct claims", func(t *testing.T) {
		generated, err := jwt.GenerateAccessToken(cfg, "user-42", []string{"admin"})
		if err != nil {
			t.Fatalf("GenerateAccessToken: %v", err)
		}
		parsed, err := jwt.ParseJTI(secret, generated.Token)
		if err != nil {
			t.Fatalf("ParseJTI: %v", err)
		}
		if parsed.UserID != "user-42" {
			t.Errorf("UserID = %q, want user-42", parsed.UserID)
		}
		if parsed.Kind != "access" {
			t.Errorf("Kind = %q, want access", parsed.Kind)
		}
		if parsed.JTI != generated.JTI {
			t.Errorf("JTI = %q, want %q", parsed.JTI, generated.JTI)
		}
	})

	t.Run("round-trip refresh token returns correct kind", func(t *testing.T) {
		generated, _ := jwt.GenerateRefreshToken(cfg, "user-7")
		parsed, err := jwt.ParseJTI(secret, generated.Token)
		if err != nil {
			t.Fatalf("ParseJTI: %v", err)
		}
		if parsed.Kind != "refresh" {
			t.Errorf("Kind = %q, want refresh", parsed.Kind)
		}
		if parsed.UserID != "user-7" {
			t.Errorf("UserID = %q, want user-7", parsed.UserID)
		}
	})

	t.Run("returns error for invalid token string", func(t *testing.T) {
		_, err := jwt.ParseJTI(secret, "not.a.valid.jwt")
		if err == nil {
			t.Fatal("expected error for invalid token")
		}
	})

	t.Run("returns error for wrong secret", func(t *testing.T) {
		generated, _ := jwt.GenerateAccessToken(cfg, "user-1", nil)
		_, err := jwt.ParseJTI([]byte("wrong-secret"), generated.Token)
		if err == nil {
			t.Fatal("expected error for wrong secret")
		}
	})

	t.Run("returns error for empty token string", func(t *testing.T) {
		_, err := jwt.ParseJTI(secret, "")
		if err == nil {
			t.Fatal("expected error for empty token")
		}
	})
}
