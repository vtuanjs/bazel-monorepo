package domain

import (
	"crypto/rand"
	"encoding/base64"
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

// Code lifetimes per kind.
const (
	EmailVerificationCodeTTL = 24 * time.Hour
	PasswordResetCodeTTL     = time.Hour
	LoginCodeTTL             = 5 * time.Minute
)

func NewEmailVerificationCode(userID string, now time.Time) UserCode {
	return newUserCode(userID, CodeKindEmailVerification, now.Add(EmailVerificationCodeTTL))
}

func NewPasswordResetCode(userID string, now time.Time) UserCode {
	return newUserCode(userID, CodeKindPasswordReset, now.Add(PasswordResetCodeTTL))
}

func NewLoginCode(userID string, now time.Time) UserCode {
	return newUserCode(userID, CodeKindLoginCode, now.Add(LoginCodeTTL))
}

// newUserCode generates a random, URL-safe 256-bit code.
func newUserCode(userID, kind string, expiresAt time.Time) UserCode {
	b := make([]byte, 32)
	_, _ = rand.Read(b) // crypto/rand.Read never returns an error (Go 1.24+)
	return UserCode{
		UserID:    userID,
		Code:      base64.URLEncoding.EncodeToString(b),
		Kind:      kind,
		ExpiresAt: expiresAt,
	}
}

// Validate reports whether the code can still be redeemed at now: not used
// and not expired. It is a cheap early check (e.g. before bcrypt); the
// authoritative check is the atomic UserRepository.MarkCodeUsed.
func (c UserCode) Validate(now time.Time) error {
	if c.UsedAt != nil {
		return errs.NewConflictError("USER_CODE_ALREADY_USED", "code already used", nil)
	}
	if !now.Before(c.ExpiresAt) {
		return errs.NewNotFoundError("USER_CODE_NOT_FOUND", "code not found or expired", nil)
	}
	return nil
}
