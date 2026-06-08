package usecase

import (
	"context"
	"time"

	authdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/auth/domain"
	userdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func (c *Command) LoginByCode(ctx context.Context, code string) (*authdomain.RefreshLoginOutput, error) {
	uc, err := c.users.FindCode(ctx, code, userdomain.CodeKindLoginCode)
	if err != nil {
		return nil, userdomain.ErrCodeNotFound
	}
	if uc.UsedAt != nil {
		return nil, userdomain.ErrCodeAlreadyUsed
	}
	if time.Now().UTC().After(uc.ExpiresAt) {
		return nil, userdomain.ErrCodeNotFound
	}
	_ = c.users.MarkCodeUsed(ctx, uc.ID)

	u, err := c.users.FindByID(ctx, uc.UserID)
	if err != nil {
		return nil, err
	}
	pair, err := c.issueTokenPair(ctx, u)
	if err != nil {
		return nil, err
	}
	return &authdomain.RefreshLoginOutput{
		ID:                  u.ID,
		Name:                u.Name,
		Email:               u.Email,
		Token:               pair.AccessToken,
		Expired:             pair.AccessExpiry.UnixMilli(),
		Role:                val.DerefStr(u.Role, ""),
		ChangePassRequired:  u.ChangePassRequired,
		RefreshToken:        pair.RefreshToken,
		RefreshTokenExpired: pair.RefreshExpiry.UnixMilli(),
	}, nil
}
