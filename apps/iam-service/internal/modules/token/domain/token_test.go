package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestNew(t *testing.T) {
	t.Parallel()

	t.Run("return token with generated ID and provided fields", func(t *testing.T) {
		expires := time.Now().Add(time.Hour)
		tok := New("user-1", "jti-abc", KindAccess, expires)
		assert.NotEmpty(t, tok.ID)
		assert.Equal(t, "user-1", tok.UserID)
		assert.Equal(t, "jti-abc", tok.JTI)
		assert.Equal(t, KindAccess, tok.Kind)
		assert.Equal(t, expires, tok.ExpiresAt)
		assert.Nil(t, tok.RevokedAt)
	})

	t.Run("return token with REFRESH kind", func(t *testing.T) {
		expires := time.Now().Add(24 * time.Hour)
		tok := New("user-2", "jti-xyz", KindRefresh, expires)
		assert.Equal(t, KindRefresh, tok.Kind)
		assert.NotEmpty(t, tok.ID)
	})
}

func TestToken_Validate(t *testing.T) {
	t.Parallel()

	t.Run("return nil when token is valid", func(t *testing.T) {
		tok := Token{ExpiresAt: time.Now().Add(time.Hour)}
		assert.Nil(t, tok.Validate())
	})

	t.Run("return error when token is revoked", func(t *testing.T) {
		now := time.Now()
		tok := Token{ExpiresAt: time.Now().Add(time.Hour), RevokedAt: &now}
		err := tok.Validate()
		assert.True(t, errs.IsUnauthorizedError(err))
	})

	t.Run("return error when token is expired", func(t *testing.T) {
		tok := Token{ExpiresAt: time.Now().Add(-time.Minute)}
		err := tok.Validate()
		assert.True(t, errs.IsUnauthorizedError(err))
	})
}

func TestToken_Revoke(t *testing.T) {
	t.Parallel()

	t.Run("set RevokedAt to current time", func(t *testing.T) {
		tok := Token{ExpiresAt: time.Now().Add(time.Hour)}
		before := time.Now()
		tok.Revoke()
		assert.NotNil(t, tok.RevokedAt)
		assert.True(t, !tok.RevokedAt.Before(before))
	})
}

func TestToken_Rotate(t *testing.T) {
	t.Parallel()

	t.Run("return token with new jti and expiry when rotated", func(t *testing.T) {
		exp := time.Now().UTC().Add(time.Hour)
		tok := New("u1", "old-jti", KindRefresh, time.Now().UTC())

		tok.Rotate("new-jti", exp)

		assert.Equal(t, "new-jti", tok.JTI)
		assert.Equal(t, exp, tok.ExpiresAt)
		assert.Equal(t, "u1", tok.UserID)
	})
}
