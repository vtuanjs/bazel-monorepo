package auth_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/vtuanjsorg/monorepo/libs/go/auth"
)

func TestNoOpValidator_Validate(t *testing.T) {
	t.Parallel()

	v := &auth.NoOpValidator{}

	t.Run("empty token returns ErrInvalidToken", func(t *testing.T) {
		claims, err := v.Validate("")
		assert.Nil(t, claims)
		assert.ErrorIs(t, err, auth.ErrInvalidToken)
	})

	t.Run("non-empty token returns claims", func(t *testing.T) {
		claims, err := v.Validate("any-token")
		assert.NoError(t, err)
		assert.NotNil(t, claims)
	})

	t.Run("returned claims have expected dev values", func(t *testing.T) {
		claims, _ := v.Validate("any-token")
		assert.Equal(t, "dev-user", claims.Subject)
		assert.Equal(t, "dev@vtuanjsorg.com", claims.Email)
		assert.NotEmpty(t, claims.Roles)
		assert.False(t, claims.ExpiresAt.IsZero())
	})

	t.Run("implements Validator interface", func(t *testing.T) {
		var _ auth.Validator = &auth.NoOpValidator{}
	})
}

func TestErrorConstants(t *testing.T) {
	t.Parallel()

	t.Run("ErrInvalidToken is not nil", func(t *testing.T) {
		assert.NotNil(t, auth.ErrInvalidToken)
	})

	t.Run("ErrExpiredToken is not nil", func(t *testing.T) {
		assert.NotNil(t, auth.ErrExpiredToken)
	})

	t.Run("ErrInvalidToken and ErrExpiredToken are distinct", func(t *testing.T) {
		assert.False(t, errors.Is(auth.ErrInvalidToken, auth.ErrExpiredToken))
	})
}
