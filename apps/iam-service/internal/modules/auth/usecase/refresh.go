package usecase

import (
	"context"
	"fmt"

	tokendomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/domain"
	userdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	sharedjwt "github.com/vtuanjsorg/monorepo/libs/go/jwt"
)

func (c *Command) Refresh(ctx context.Context, in RefreshInput) (*TokenPairOutput, error) {
	parsed, err := sharedjwt.ParseJTI(c.jwt.Secret, in.RefreshToken)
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
	return c.issueTokenPair(ctx, u)
}
