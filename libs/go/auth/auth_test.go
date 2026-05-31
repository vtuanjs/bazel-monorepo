package auth_test

import (
	"errors"
	"testing"

	"github.com/vtuanjsorg/monorepo/libs/go/auth"
)

func TestNoOpValidator_Validate(t *testing.T) {
	t.Parallel()

	v := &auth.NoOpValidator{}

	t.Run("empty token returns ErrInvalidToken", func(t *testing.T) {
		claims, err := v.Validate("")
		if claims != nil {
			t.Fatalf("expected nil claims, got %v", claims)
		}
		if !errors.Is(err, auth.ErrInvalidToken) {
			t.Fatalf("expected ErrInvalidToken, got %v", err)
		}
	})

	t.Run("non-empty token returns claims", func(t *testing.T) {
		claims, err := v.Validate("any-token")
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}
		if claims == nil {
			t.Fatal("expected non-nil claims")
		}
	})

	t.Run("returned claims have expected dev values", func(t *testing.T) {
		claims, _ := v.Validate("any-token")
		if claims.Subject != "dev-user" {
			t.Errorf("Subject = %q, want dev-user", claims.Subject)
		}
		if claims.Email != "dev@vtuanjsorg.com" {
			t.Errorf("Email = %q, want dev@vtuanjsorg.com", claims.Email)
		}
		if len(claims.Roles) == 0 {
			t.Error("expected non-empty Roles")
		}
		if claims.ExpiresAt.IsZero() {
			t.Error("expected non-zero ExpiresAt")
		}
	})

	t.Run("implements Validator interface", func(t *testing.T) {
		var _ auth.Validator = &auth.NoOpValidator{}
	})
}

func TestErrorConstants(t *testing.T) {
	t.Parallel()

	t.Run("ErrInvalidToken is not nil", func(t *testing.T) {
		if auth.ErrInvalidToken == nil {
			t.Fatal("ErrInvalidToken must not be nil")
		}
	})

	t.Run("ErrExpiredToken is not nil", func(t *testing.T) {
		if auth.ErrExpiredToken == nil {
			t.Fatal("ErrExpiredToken must not be nil")
		}
	})

	t.Run("ErrInvalidToken and ErrExpiredToken are distinct", func(t *testing.T) {
		if errors.Is(auth.ErrInvalidToken, auth.ErrExpiredToken) {
			t.Fatal("ErrInvalidToken and ErrExpiredToken must be distinct errors")
		}
	})
}
