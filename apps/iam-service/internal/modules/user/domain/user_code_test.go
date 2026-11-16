package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestUserCode_Validate(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

	t.Run("return nil when code is unused and unexpired", func(t *testing.T) {
		c := UserCode{ExpiresAt: now.Add(time.Minute)}
		assert.NoError(t, c.Validate(now))
	})

	t.Run("return conflict when code already used", func(t *testing.T) {
		used := now.Add(-time.Minute)
		c := UserCode{ExpiresAt: now.Add(time.Minute), UsedAt: &used}
		assert.True(t, errs.IsKey(c.Validate(now), "USER_CODE_ALREADY_USED"))
	})

	t.Run("return not found when code expired", func(t *testing.T) {
		c := UserCode{ExpiresAt: now.Add(-time.Second)}
		assert.True(t, errs.IsKey(c.Validate(now), "USER_CODE_NOT_FOUND"))
	})

	t.Run("return not found when code expires exactly now", func(t *testing.T) {
		c := UserCode{ExpiresAt: now}
		assert.True(t, errs.IsKey(c.Validate(now), "USER_CODE_NOT_FOUND"))
	})
}

func TestNewUserCodes(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

	cases := []struct {
		name    string
		newCode func(string, time.Time) UserCode
		kind    string
		ttl     time.Duration
	}{
		{"return email verification code valid for 24h", NewEmailVerificationCode, CodeKindEmailVerification, 24 * time.Hour},
		{"return password reset code valid for 1h", NewPasswordResetCode, CodeKindPasswordReset, time.Hour},
		{"return login code valid for 5m", NewLoginCode, CodeKindLoginCode, 5 * time.Minute},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := tc.newCode("u1", now)
			assert.Equal(t, "u1", c.UserID)
			assert.Equal(t, tc.kind, c.Kind)
			assert.Equal(t, now.Add(tc.ttl), c.ExpiresAt)
			assert.Len(t, c.Code, 44) // base64 of 32 random bytes
			assert.Nil(t, c.UsedAt)
		})
	}

	t.Run("return a different code on each call", func(t *testing.T) {
		assert.NotEqual(t, NewLoginCode("u1", now).Code, NewLoginCode("u1", now).Code)
	})
}
