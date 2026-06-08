package usecase

import (
	"context"

	authdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/auth/domain"
	userdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	sharedcrypto "github.com/vtuanjsorg/monorepo/libs/go/crypto"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func (c *Command) RefreshLogin(ctx context.Context, in authdomain.LoginInput) (*authdomain.RefreshLoginOutput, error) {
	u, err := c.users.FindByEmail(ctx, in.Username)
	if err != nil {
		return nil, userdomain.ErrInvalidCredentials
	}
	if !u.IsActive() {
		return nil, userdomain.ErrAccountNotActive
	}
	if err := sharedcrypto.Verify(in.Password, u.Password); err != nil {
		return nil, userdomain.ErrInvalidCredentials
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
