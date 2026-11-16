package domain

import (
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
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
		ID:        idutil.Uuidv7(),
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

// Rotate re-points the stored refresh token at a newly issued one (same row,
// new JTI and expiry), so the previous refresh token stops matching.
func (t *Token) Rotate(jti string, expiresAt time.Time) {
	t.JTI = jti
	t.ExpiresAt = expiresAt
}
