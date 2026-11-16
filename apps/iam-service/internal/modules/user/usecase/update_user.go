package usecase

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"time"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	sharedcrypto "github.com/vtuanjsorg/monorepo/libs/go/crypto"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

// findUsableCode loads a code and rejects it early if used or expired — cheap,
// so a garbage code never reaches bcrypt or a transaction. MarkCodeUsed is
// still the authoritative (atomic) check against concurrent redemption.
func (c *command) findUsableCode(ctx context.Context, code, kind string) (*domain.UserCode, error) {
	uc, err := c.users.FindCode(ctx, code, kind)
	if err != nil {
		if errs.IsNotFoundError(err) {
			return nil, errs.NewNotFoundError("USER_CODE_NOT_FOUND", "code not found or expired", nil)
		}
		return nil, err
	}
	if err := uc.Validate(time.Now().UTC()); err != nil {
		return nil, err
	}
	return uc, nil
}

func (c *command) VerifyEmail(ctx context.Context, code string) (*domain.UserOutput, error) {
	uc, err := c.findUsableCode(ctx, code, domain.CodeKindEmailVerification)
	if err != nil {
		return nil, err
	}
	var saved *domain.User
	err = transaction.WithTx(ctx, c.db, func(txCtx context.Context) error {
		if err := c.users.MarkCodeUsed(txCtx, uc.ID); err != nil {
			return err
		}
		saved, err = c.users.RetryUpdateUser(txCtx, uc.UserID, func(u *domain.User) error {
			if u.Activated {
				return errs.NewConflictError("USER_ACCOUNT_ALREADY_ACTIVE", "account is already active", nil)
			}
			u.Activated = true
			return nil
		})
		return err
	})
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(saved), nil
}

func (c *command) ResendVerification(ctx context.Context, username string) error {
	u, err := c.users.FindByEmail(ctx, username)
	if err != nil {
		return nil
	}
	if u.Activated {
		return nil
	}
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	code := base64.URLEncoding.EncodeToString(b)
	expiresAt := time.Now().UTC().Add(24 * time.Hour)
	_ = c.users.SaveCode(ctx, &domain.UserCode{
		UserID:    u.ID,
		Code:      code,
		Kind:      domain.CodeKindEmailVerification,
		ExpiresAt: expiresAt,
	})
	return nil
}

func (c *command) ForgotPassword(ctx context.Context, username string) (*domain.UserOutput, error) {
	u, err := c.users.FindByEmail(ctx, username)
	if err != nil {
		return &domain.UserOutput{}, nil
	}
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	code := base64.URLEncoding.EncodeToString(b)
	expiresAt := time.Now().UTC().Add(1 * time.Hour)
	_ = c.users.SaveCode(ctx, &domain.UserCode{
		UserID:    u.ID,
		Code:      code,
		Kind:      domain.CodeKindPasswordReset,
		ExpiresAt: expiresAt,
	})
	return domain.ToOutput(u), nil
}

func (c *command) ResetPassword(ctx context.Context, code, newPassword string) (*domain.UserOutput, error) {
	uc, err := c.findUsableCode(ctx, code, domain.CodeKindPasswordReset)
	if err != nil {
		return nil, err
	}
	hashed, err := sharedcrypto.Hash(newPassword)
	if err != nil {
		return nil, err
	}
	var saved *domain.User
	err = transaction.WithTx(ctx, c.db, func(txCtx context.Context) error {
		// Atomic consume: of two concurrent resets with the same code, only one
		// gets past here; the loser's tx rolls back without touching the user.
		if err := c.users.MarkCodeUsed(txCtx, uc.ID); err != nil {
			return err
		}
		saved, err = c.users.RetryUpdateUser(txCtx, uc.UserID, func(u *domain.User) error {
			u.Password = hashed
			u.ChangePassRequired = false
			return nil
		})
		return err
	})
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(saved), nil
}

func (c *command) ChangePassword(ctx context.Context, oldPassword, newPassword string) (*domain.UserOutput, error) {
	userID := cserver.UserIDFromCtx(ctx)
	// Hash doesn't depend on the stored user, so do it once up front instead of
	// on every conflict retry.
	hashed, err := sharedcrypto.Hash(newPassword)
	if err != nil {
		return nil, err
	}
	// RetryUpdateUser opens no transaction, so the bcrypt Verify inside mutateFn
	// holds no DB connection; it only re-runs on a (rare) version conflict.
	result, err := c.users.RetryUpdateUser(ctx, userID, func(u *domain.User) error {
		if err := sharedcrypto.Verify(oldPassword, u.Password); err != nil {
			return errs.NewUnauthorizedError("USER_WRONG_PASSWORD", "current password is incorrect", nil)
		}
		u.Password = hashed
		u.ChangePassRequired = false
		u.UpdatedByID = userID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(result), nil
}

func (c *command) ActivateUser(ctx context.Context, id string) (*domain.UserOutput, error) {
	result, err := c.users.RetryUpdateUser(ctx, id, func(u *domain.User) error {
		u.Activated = true
		u.UpdatedByID = cserver.UserIDFromCtx(ctx)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(result), nil
}

func (c *command) BlockUser(ctx context.Context, id string) (*domain.UserOutput, error) {
	result, err := c.users.RetryUpdateUser(ctx, id, func(u *domain.User) error {
		u.Locked = true
		u.UpdatedByID = cserver.UserIDFromCtx(ctx)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(result), nil
}

func (c *command) UnlockUser(ctx context.Context, id string) (*domain.UserOutput, error) {
	result, err := c.users.RetryUpdateUser(ctx, id, func(u *domain.User) error {
		u.Locked = false
		u.UpdatedByID = cserver.UserIDFromCtx(ctx)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(result), nil
}
