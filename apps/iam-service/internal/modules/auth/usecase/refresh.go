package usecase

import (
	"context"
	"fmt"

	sharedjwt "github.com/vtuanjsorg/monorepo/libs/go/jwt"
	tokendomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/domain"
	userdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
)

func (c *Command) Refresh(ctx context.Context, in RefreshInput) (*TokenPairOutput, error) {
	parsed, err := sharedjwt.ParseJTI(c.jwt.Secret, in.RefreshToken)
	if err != nil || parsed.Kind != string(tokendomain.KindRefresh) {
		return nil, fmt.Errorf("invalid refresh token")
	}
	stored, err := c.tokens.FindTokenDataByJTI(ctx, parsed.JTI)
	if err != nil {
		return nil, tokendomain.ErrNotFound
	}
	if stored.IsRevoked() {
		return nil, tokendomain.ErrRevoked
	}
	if stored.IsExpired() {
		return nil, tokendomain.ErrExpired
	}
	stored.Revoke()
	_ = c.tokens.SaveTokenData(ctx, stored)

	u, err := c.users.FindAuthUserByID(ctx, parsed.UserID)
	if err != nil {
		return nil, userdomain.ErrNotFound
	}
	return c.issueTokenPair(ctx, u)
}
