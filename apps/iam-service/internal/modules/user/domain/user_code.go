package domain

import (
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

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
