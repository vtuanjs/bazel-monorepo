package usecase

import (
	"context"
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
func (c *Command) findUsableCode(ctx context.Context, code, kind string) (*domain.UserCode, error) {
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

func (c *Command) ForgotPassword(ctx context.Context, username string) (*domain.UserOutput, error) {
	u, err := c.users.FindByEmail(ctx, username)
	if err != nil {
		return &domain.UserOutput{}, nil
	}
	uc := domain.NewPasswordResetCode(u.ID, time.Now().UTC())
	_ = c.users.SaveCode(ctx, &uc)
	return domain.ToOutput(u), nil
}

func (c *Command) ResetPassword(ctx context.Context, code, newPassword string) (*domain.UserOutput, error) {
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
			u.ResetPassword(hashed)
			// Unauthenticated: the user proved ownership via the reset code.
			u.MarkUpdated(u.ID)
			return nil
		})
		return err
	})
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(saved), nil
}

func (c *Command) ChangePassword(ctx context.Context, oldPassword, newPassword string) (*domain.UserOutput, error) {
	userID := cserver.UserIDFromCtx(ctx)
	// Hash doesn't depend on the stored user, so do it once up front instead of
	// on every conflict retry.
	hashed, err := sharedcrypto.Hash(newPassword)
	if err != nil {
		return nil, err
	}
	// RetryUpdateUser opens no transaction, so the bcrypt Verify inside
	// ChangePassword holds no DB connection; it only re-runs on a (rare)
	// version conflict.
	result, err := c.users.RetryUpdateUser(ctx, userID, func(u *domain.User) error {
		if err := u.ChangePassword(oldPassword, hashed); err != nil {
			return err
		}
		u.MarkUpdated(userID)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(result), nil
}
