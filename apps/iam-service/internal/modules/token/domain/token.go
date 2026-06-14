package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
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
	Version   int32
	UpdatedAt time.Time
}

func New(userID string, jti string, kind Kind, expiresAt time.Time) Token {
	now := time.Now().UTC()
	return Token{
		ID:        uuid.Must(uuid.NewV7()).String(),
		UserID:    userID,
		JTI:       jti,
		Kind:      kind,
		ExpiresAt: expiresAt,
		CreatedAt: now,
		Version:   1,
		UpdatedAt: now,
	}
}

func (t *Token) Validate() error {
	if t.RevokedAt != nil {
		return errs.NewUnauthorizedError("TOKEN_REVOKED", "token has been revoked", nil)
	}
	if time.Now().UTC().After(t.ExpiresAt) {
		return errs.NewUnauthorizedError("TOKEN_EXPIRED", "token has expired", nil)
	}
	return nil
}

func (t *Token) Revoke() {
	now := time.Now().UTC()
	t.RevokedAt = &now
}
