package usecase

import (
	"context"
	"fmt"
	"time"

	tokendomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/domain"
	userdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	sharedjwt "github.com/vtuanjsorg/monorepo/libs/go/jwt"
)

type tokenPairResult struct {
	AccessToken   string
	RefreshToken  string
	AccessExpiry  time.Time
	RefreshExpiry time.Time
}

func (c *command) issueTokenPair(ctx context.Context, u *userdomain.User) (*tokenPairResult, error) {
	return c.issueTokenPairFromInput(ctx, sharedjwt.AccessTokenInput{
		UserID: u.ID,
		Role:   string(u.Role),
	})
}

func (c *command) issueTokenPairFromInput(ctx context.Context, input sharedjwt.AccessTokenInput) (*tokenPairResult, error) {
	access, err := sharedjwt.GenerateAccessToken(c.jwt, input)
	if err != nil {
		return nil, fmt.Errorf("generate access token: %w", err)
	}
	refresh, err := sharedjwt.GenerateRefreshToken(c.jwt, sharedjwt.AccessTokenInput{
		UserID:  input.UserID,
		Role:    input.Role,
		OrgID:   input.OrgID,
		OrgCode: input.OrgCode,
	})
	if err != nil {
		return nil, fmt.Errorf("generate refresh token: %w", err)
	}
	rt := tokendomain.New(input.UserID, refresh.JTI, tokendomain.KindRefresh, refresh.ExpiresAt)
	_ = c.tokens.SaveToken(ctx, &rt)
	return &tokenPairResult{
		AccessToken:   access.Token,
		RefreshToken:  refresh.Token,
		AccessExpiry:  access.ExpiresAt,
		RefreshExpiry: refresh.ExpiresAt,
	}, nil
}
