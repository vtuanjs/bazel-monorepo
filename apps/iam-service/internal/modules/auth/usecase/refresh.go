package usecase

import (
	"context"

	authdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/auth/domain"
	tokendomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	sharedjwt "github.com/vtuanjsorg/monorepo/libs/go/jwt"
)

func (c *command) GenerateToken(ctx context.Context, refreshToken string) (*authdomain.GenerateTokenOutput, error) {
	parsed, err := sharedjwt.ParseJTI(c.jwt.Secret, refreshToken)
	if err != nil || parsed.Kind != string(tokendomain.KindRefresh) {
		return nil, errs.NewUnauthorizedError("INVALID_REFRESH_TOKEN", "invalid refresh token", nil)
	}
	stored, err := c.tokens.GetTokenByJTI(ctx, parsed.JTI)
	if err != nil {
		return nil, err
	}
	if err := stored.Validate(); err != nil {
		return nil, err
	}
	stored.Revoke()
	_ = c.tokens.SaveToken(ctx, stored)

	u, err := c.users.GetUserByIDForCmd(ctx, parsed.UserID)
	if err != nil {
		return nil, errs.NewNotFoundError("USER_NOT_FOUND", "user not found", nil)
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
