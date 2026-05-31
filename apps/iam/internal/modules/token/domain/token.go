package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

var (
	ErrNotFound = errs.NewNotFoundError("token.not_found", "token not found", nil)
	ErrRevoked  = errs.NewUnauthorizedError("token.revoked", "token has been revoked", nil)
	ErrExpired  = errs.NewUnauthorizedError("token.expired", "token has expired", nil)
)

type Kind string

const (
	KindAccess  Kind = "ACCESS"
	KindRefresh Kind = "REFRESH"
)

type Token struct {
	ID        string
	UserID    string
	JTI       string
	Kind      Kind
	ExpiresAt time.Time
	RevokedAt *time.Time
	CreatedAt time.Time
}

func New(userID string, jti string, kind Kind, expiresAt time.Time) *Token {
	return &Token{
		ID:        uuid.Must(uuid.NewV7()).String(),
		UserID:    userID,
		JTI:       jti,
		Kind:      kind,
		ExpiresAt: expiresAt,
		CreatedAt: time.Now().UTC(),
	}
}

func (t *Token) Validate() error {
	if t.RevokedAt != nil {
		return ErrRevoked
	}
	if time.Now().UTC().After(t.ExpiresAt) {
		return ErrExpired
	}
	return nil
}

func (t *Token) Revoke() {
	now := time.Now().UTC()
	t.RevokedAt = &now
}

// TokenData holds token fields needed by auth application.
type TokenData struct {
	ID        string
	UserID    string
	JTI       string
	Kind      string
	ExpiresAt time.Time
	RevokedAt *time.Time
}

func (t *TokenData) IsRevoked() bool { return t.RevokedAt != nil }
func (t *TokenData) IsExpired() bool { return time.Now().UTC().After(t.ExpiresAt) }
func (t *TokenData) Revoke() {
	now := time.Now().UTC()
	t.RevokedAt = &now
}
