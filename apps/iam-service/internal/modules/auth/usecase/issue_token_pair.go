package usecase

import (
	"context"
	"fmt"
	"time"

	tokendomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/domain"
	userdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	sharedjwt "github.com/vtuanjsorg/monorepo/libs/go/jwt"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

type tokenPairResult struct {
	AccessToken   string
	RefreshToken  string
	AccessExpiry  time.Time
	RefreshExpiry time.Time
}

func (c *Command) issueTokenPair(ctx context.Context, u *userdomain.User) (*tokenPairResult, error) {
	access, err := sharedjwt.GenerateAccessToken(c.jwt, sharedjwt.AccessTokenInput{
		UserID: u.ID,
		Role:   val.DerefStr(u.Role, ""),
	})
	if err != nil {
		return nil, fmt.Errorf("generate access token: %w", err)
	}
	refresh, err := sharedjwt.GenerateRefreshToken(c.jwt, u.ID)
	if err != nil {
		return nil, fmt.Errorf("generate refresh token: %w", err)
	}
	_ = c.tokens.Save(ctx, tokendomain.New(u.ID, access.JTI, tokendomain.KindAccess, access.ExpiresAt))
	_ = c.tokens.Save(ctx, tokendomain.New(u.ID, refresh.JTI, tokendomain.KindRefresh, refresh.ExpiresAt))
	return &tokenPairResult{
		AccessToken:   access.Token,
		RefreshToken:  refresh.Token,
		AccessExpiry:  access.ExpiresAt,
		RefreshExpiry: refresh.ExpiresAt,
	}, nil
}

func (c *Command) issueAccessToken(ctx context.Context, u *userdomain.User) (*sharedjwt.GeneratedToken, error) {
	access, err := sharedjwt.GenerateAccessToken(c.jwt, sharedjwt.AccessTokenInput{
		UserID: u.ID,
		Role:   val.DerefStr(u.Role, ""),
	})
	if err != nil {
		return nil, fmt.Errorf("generate access token: %w", err)
	}
	_ = c.tokens.Save(ctx, tokendomain.New(u.ID, access.JTI, tokendomain.KindAccess, access.ExpiresAt))
	return access, nil
}
