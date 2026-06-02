package usecase

import (
	"context"
	"fmt"

	tokendomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/domain"
	userdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	sharedjwt "github.com/vtuanjsorg/monorepo/libs/go/jwt"
)

func (c *Command) issueTokenPair(ctx context.Context, u *userdomain.User) (*TokenPairOutput, error) {
	access, err := sharedjwt.GenerateAccessToken(c.jwt, u.ID, u.RoleNames())
	if err != nil {
		return nil, fmt.Errorf("generate access token: %w", err)
	}
	refresh, err := sharedjwt.GenerateRefreshToken(c.jwt, u.ID)
	if err != nil {
		return nil, fmt.Errorf("generate refresh token: %w", err)
	}
	_ = c.tokens.Save(ctx, tokendomain.New(u.ID, access.JTI, tokendomain.KindAccess, access.ExpiresAt))
	_ = c.tokens.Save(ctx, tokendomain.New(u.ID, refresh.JTI, tokendomain.KindRefresh, refresh.ExpiresAt))
	return &TokenPairOutput{AccessToken: access.Token, RefreshToken: refresh.Token, TokenType: "Bearer"}, nil
}
