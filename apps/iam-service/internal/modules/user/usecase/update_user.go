package usecase

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"time"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	sharedcrypto "github.com/vtuanjsorg/monorepo/libs/go/crypto"
)

func (c *command) VerifyEmail(ctx context.Context, code string) (*domain.UserOutput, error) {
	uc, err := c.users.FindCode(ctx, code, domain.CodeKindEmailVerification)
	if err != nil {
		return nil, domain.ErrCodeNotFound
	}
	if uc.UsedAt != nil {
		return nil, domain.ErrCodeAlreadyUsed
	}
	if err := c.users.MarkCodeUsed(ctx, uc.ID); err != nil {
		return nil, err
	}
	u, err := c.users.FindByID(ctx, uc.UserID)
	if err != nil {
		return nil, err
	}
	if u.Activated {
		return nil, domain.ErrAccountAlreadyActive
	}
	u.Activated = true
	if err := c.users.Update(ctx, u); err != nil {
		return nil, err
	}
	return domain.ToOutput(u), nil
}

func (c *command) ResendVerification(ctx context.Context, username string) error {
	u, err := c.users.FindByEmail(ctx, username)
	if err != nil {
		// Don't reveal whether the email exists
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
		// Don't reveal whether the email exists — return a blank output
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
	uc, err := c.users.FindCode(ctx, code, domain.CodeKindPasswordReset)
	if err != nil {
		return nil, domain.ErrCodeNotFound
	}
	if uc.UsedAt != nil {
		return nil, domain.ErrCodeAlreadyUsed
	}
	if err := c.users.MarkCodeUsed(ctx, uc.ID); err != nil {
		return nil, err
	}
	u, err := c.users.FindByID(ctx, uc.UserID)
	if err != nil {
		return nil, err
	}
	hashed, err := sharedcrypto.Hash(newPassword)
	if err != nil {
		return nil, err
	}
	u.Password = hashed
	u.ChangePassRequired = false
	if err := c.users.Update(ctx, u); err != nil {
		return nil, err
	}
	return domain.ToOutput(u), nil
}

func (c *command) ChangePassword(ctx context.Context, userID, oldPassword, newPassword string) (*domain.UserOutput, error) {
	u, err := c.users.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if err := sharedcrypto.Verify(oldPassword, u.Password); err != nil {
		return nil, domain.ErrWrongPassword
	}
	hashed, err := sharedcrypto.Hash(newPassword)
	if err != nil {
		return nil, err
	}
	u.Password = hashed
	u.ChangePassRequired = false
	if err := c.users.Update(ctx, u); err != nil {
		return nil, err
	}
	return domain.ToOutput(u), nil
}

func (c *command) ActivateUser(ctx context.Context, id string) (*domain.UserOutput, error) {
	u, err := c.users.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	u.Activated = true
	if err := c.users.Update(ctx, u); err != nil {
		return nil, err
	}
	return domain.ToOutput(u), nil
}

func (c *command) BlockUser(ctx context.Context, id string) (*domain.UserOutput, error) {
	u, err := c.users.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	u.Locked = true
	if err := c.users.Update(ctx, u); err != nil {
		return nil, err
	}
	return domain.ToOutput(u), nil
}

func (c *command) UnlockUser(ctx context.Context, id string) (*domain.UserOutput, error) {
	u, err := c.users.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	u.Locked = false
	if err := c.users.Update(ctx, u); err != nil {
		return nil, err
	}
	return domain.ToOutput(u), nil
}
