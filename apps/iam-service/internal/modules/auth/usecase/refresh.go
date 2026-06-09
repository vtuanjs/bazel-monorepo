package usecase

import (
	"context"
	"fmt"

	authdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/auth/domain"
	tokendomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/domain"
	userdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	sharedjwt "github.com/vtuanjsorg/monorepo/libs/go/jwt"
)

func (c *command) GenerateToken(ctx context.Context, refreshToken string) (*authdomain.GenerateTokenOutput, error) {
	parsed, err := sharedjwt.ParseJTI(c.jwt.Secret, refreshToken)
	if err != nil || parsed.Kind != string(tokendomain.KindRefresh) {
		return nil, fmt.Errorf("invalid refresh token")
	}
	stored, err := c.tokens.FindByJTI(ctx, parsed.JTI)
	if err != nil {
		return nil, tokendomain.ErrNotFound
	}
	if err := stored.Validate(); err != nil {
		return nil, err
	}
	stored.Revoke()
	_ = c.tokens.Save(ctx, stored)

	u, err := c.users.FindByID(ctx, parsed.UserID)
	if err != nil {
		return nil, userdomain.ErrNotFound
	}
	pair, err := c.issueTokenPair(ctx, u)
	if err != nil {
		return nil, err
	}
	return &authdomain.GenerateTokenOutput{
		AccessToken:           pair.AccessToken,
		AccessTokenExpiresAt:  pair.AccessExpiry.UnixMilli(),
		RefreshToken:          pair.RefreshToken,
		RefreshTokenExpiresAt: pair.RefreshExpiry.UnixMilli(),
	}, nil
}
