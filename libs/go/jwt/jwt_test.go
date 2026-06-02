package jwt_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/vtuanjsorg/monorepo/libs/go/jwt"
)

func TestNewConfig(t *testing.T) {
	t.Parallel()

	t.Run("parses valid durations", func(t *testing.T) {
		cfg, err := jwt.NewConfig("secret", "15m", "168h")
		assert.NoError(t, err)
		assert.Equal(t, "secret", string(cfg.Secret))
		assert.Equal(t, 15*time.Minute, cfg.AccessTTL)
		assert.Equal(t, 168*time.Hour, cfg.RefreshTTL)
	})

	t.Run("returns error for invalid access TTL", func(t *testing.T) {
		_, err := jwt.NewConfig("secret", "bad-duration", "7d")
		assert.Error(t, err)
	})

	t.Run("returns error for invalid refresh TTL", func(t *testing.T) {
		_, err := jwt.NewConfig("secret", "15m", "bad-duration")
		assert.Error(t, err)
	})
}

func TestGenerateAccessToken(t *testing.T) {
	t.Parallel()

	cfg, _ := jwt.NewConfig("test-secret", "15m", "168h")

	t.Run("returns non-empty token and JTI", func(t *testing.T) {
		tok, err := jwt.GenerateAccessToken(cfg, "user-1", []string{"admin"})
		assert.NoError(t, err)
		assert.NotEmpty(t, tok.Token)
		assert.NotEmpty(t, tok.JTI)
	})

	t.Run("ExpiresAt is in the future", func(t *testing.T) {
		tok, _ := jwt.GenerateAccessToken(cfg, "user-1", nil)
		assert.True(t, tok.ExpiresAt.After(time.Now()))
	})
}

func TestGenerateRefreshToken(t *testing.T) {
	t.Parallel()

	cfg, _ := jwt.NewConfig("test-secret", "15m", "168h")

	t.Run("returns non-empty token and JTI", func(t *testing.T) {
		tok, err := jwt.GenerateRefreshToken(cfg, "user-1")
		assert.NoError(t, err)
		assert.NotEmpty(t, tok.Token)
		assert.NotEmpty(t, tok.JTI)
	})

	t.Run("refresh token has longer TTL than access token", func(t *testing.T) {
		access, _ := jwt.GenerateAccessToken(cfg, "user-1", nil)
		refresh, _ := jwt.GenerateRefreshToken(cfg, "user-1")
		assert.True(t, refresh.ExpiresAt.After(access.ExpiresAt))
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
		assert.NoError(t, err)
		parsed, err := jwt.ParseJTI(secret, generated.Token)
		assert.NoError(t, err)
		assert.Equal(t, "user-42", parsed.UserID)
		assert.Equal(t, "access", parsed.Kind)
		assert.Equal(t, generated.JTI, parsed.JTI)
	})

	t.Run("round-trip refresh token returns correct kind", func(t *testing.T) {
		generated, _ := jwt.GenerateRefreshToken(cfg, "user-7")
		parsed, err := jwt.ParseJTI(secret, generated.Token)
		assert.NoError(t, err)
		assert.Equal(t, "refresh", parsed.Kind)
		assert.Equal(t, "user-7", parsed.UserID)
	})

	t.Run("returns error for invalid token string", func(t *testing.T) {
		_, err := jwt.ParseJTI(secret, "not.a.valid.jwt")
		assert.Error(t, err)
	})

	t.Run("returns error for wrong secret", func(t *testing.T) {
		generated, _ := jwt.GenerateAccessToken(cfg, "user-1", nil)
		_, err := jwt.ParseJTI([]byte("wrong-secret"), generated.Token)
		assert.Error(t, err)
	})

	t.Run("returns error for empty token string", func(t *testing.T) {
		_, err := jwt.ParseJTI(secret, "")
		assert.Error(t, err)
	})
}
