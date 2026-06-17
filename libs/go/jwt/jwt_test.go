package jwt

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewConfig(t *testing.T) {
	t.Parallel()

	t.Run("parses valid durations", func(t *testing.T) {
		cfg, err := NewConfig("secret", "15m", "168h")
		assert.NoError(t, err)
		assert.Equal(t, "secret", string(cfg.Secret))
		assert.Equal(t, 15*time.Minute, cfg.AccessTTL)
		assert.Equal(t, 168*time.Hour, cfg.RefreshTTL)
	})

	t.Run("parses day-suffix durations", func(t *testing.T) {
		cfg, err := NewConfig("secret", "15m", "7d")
		assert.NoError(t, err)
		assert.Equal(t, 7*24*time.Hour, cfg.RefreshTTL)
	})

	t.Run("returns error for malformed day-suffix duration", func(t *testing.T) {
		_, err := NewConfig("secret", "15m", "xd")
		assert.Error(t, err)
	})

	t.Run("returns error for invalid access TTL", func(t *testing.T) {
		_, err := NewConfig("secret", "bad-duration", "7d")
		assert.Error(t, err)
	})

	t.Run("returns error for invalid refresh TTL", func(t *testing.T) {
		_, err := NewConfig("secret", "15m", "bad-duration")
		assert.Error(t, err)
	})
}

func TestGenerateAccessToken(t *testing.T) {
	t.Parallel()

	cfg, _ := NewConfig("test-secret", "15m", "168h")

	t.Run("returns non-empty token and JTI", func(t *testing.T) {
		tok, err := GenerateAccessToken(cfg, AccessTokenInput{UserID: "user-1"})
		assert.NoError(t, err)
		assert.NotEmpty(t, tok.Token)
		assert.NotEmpty(t, tok.JTI)
	})

	t.Run("ExpiresAt is in the future", func(t *testing.T) {
		tok, _ := GenerateAccessToken(cfg, AccessTokenInput{UserID: "user-1"})
		assert.True(t, tok.ExpiresAt.After(time.Now()))
	})
}

func TestGenerateRefreshToken(t *testing.T) {
	t.Parallel()

	cfg, _ := NewConfig("test-secret", "15m", "168h")

	t.Run("returns non-empty token and JTI", func(t *testing.T) {
		tok, err := GenerateRefreshToken(cfg, AccessTokenInput{UserID: "user-1"})
		assert.NoError(t, err)
		assert.NotEmpty(t, tok.Token)
		assert.NotEmpty(t, tok.JTI)
	})

	t.Run("refresh token has longer TTL than access token", func(t *testing.T) {
		access, _ := GenerateAccessToken(cfg, AccessTokenInput{UserID: "user-1"})
		refresh, _ := GenerateRefreshToken(cfg, AccessTokenInput{UserID: "user-1"})
		assert.True(t, refresh.ExpiresAt.After(access.ExpiresAt))
	})
}

func TestParseJTI(t *testing.T) {
	t.Parallel()

	secret := []byte("test-secret")
	cfg := Config{
		Secret:     secret,
		AccessTTL:  15 * time.Minute,
		RefreshTTL: 7 * 24 * time.Hour,
	}

	t.Run("round-trip access token returns correct claims", func(t *testing.T) {
		generated, err := GenerateAccessToken(cfg, AccessTokenInput{UserID: "user-42", Role: "ADMIN", OrgID: "org-1", OrgCode: "acme", OrgRoles: []string{"MEMBER", "OWNER"}})
		assert.NoError(t, err)
		parsed, err := ParseJTI(secret, generated.Token)
		assert.NoError(t, err)
		assert.Equal(t, "user-42", parsed.UserID)
		assert.Equal(t, "ACCESS", parsed.Kind)
		assert.Equal(t, generated.JTI, parsed.JTI)
		assert.Equal(t, "ADMIN", parsed.Role)
		assert.Equal(t, "org-1", parsed.OrgID)
		assert.Equal(t, "acme", parsed.OrgCode)
		assert.Equal(t, []string{"MEMBER", "OWNER"}, parsed.OrgRoles)
	})

	t.Run("round-trip refresh token returns correct kind", func(t *testing.T) {
		generated, _ := GenerateRefreshToken(cfg, AccessTokenInput{UserID: "user-7", OrgID: "org-1", OrgCode: "acme", OrgRoles: []string{"MEMBER"}})
		parsed, err := ParseJTI(secret, generated.Token)
		assert.NoError(t, err)
		assert.Equal(t, "REFRESH", parsed.Kind)
		assert.Equal(t, "user-7", parsed.UserID)
		assert.Equal(t, "org-1", parsed.OrgID)
		assert.Equal(t, "acme", parsed.OrgCode)
		assert.Equal(t, []string{"MEMBER"}, parsed.OrgRoles)
	})

	t.Run("returns error for invalid token string", func(t *testing.T) {
		_, err := ParseJTI(secret, "not.a.valid.jwt")
		assert.Error(t, err)
	})

	t.Run("returns error for wrong secret", func(t *testing.T) {
		generated, _ := GenerateAccessToken(cfg, AccessTokenInput{UserID: "user-1"})
		_, err := ParseJTI([]byte("wrong-secret"), generated.Token)
		assert.Error(t, err)
	})

	t.Run("returns error for empty token string", func(t *testing.T) {
		_, err := ParseJTI(secret, "")
		assert.Error(t, err)
	})
}
