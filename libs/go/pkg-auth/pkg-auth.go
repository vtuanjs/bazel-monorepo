// Package auth provides token validation primitives for services.
// This is a stable public API — changes require coordination with all consumers.
// See libs/go/pkg-auth/README.md for the stability commitment.
package auth

import (
	"errors"
	"time"
)

// Claims represents validated token claims.
type Claims struct {
	Subject   string
	Email     string
	Roles     []string
	ExpiresAt time.Time
}

// ErrInvalidToken is returned when a token fails validation.
var ErrInvalidToken = errors.New("invalid token")

// ErrExpiredToken is returned when a token is expired.
var ErrExpiredToken = errors.New("token expired")

// Validator validates tokens and returns claims.
type Validator interface {
	Validate(token string) (*Claims, error)
}

// NoOpValidator is a development validator that always succeeds.
// Replace with a real JWT validator in production.
type NoOpValidator struct{}

func (v *NoOpValidator) Validate(token string) (*Claims, error) {
	if token == "" {
		return nil, ErrInvalidToken
	}
	return &Claims{
		Subject:   "dev-user",
		Email:     "dev@vtuanjsorg.com",
		Roles:     []string{"user"},
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}, nil
}
