package usecase

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	sharedjwt "github.com/vtuanjsorg/monorepo/libs/go/jwt"
	tokendomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/domain"
	userdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
)

func (c *Command) issueTokenPair(ctx context.Context, u *userdomain.UserAuth) (*TokenPairOutput, error) {
	access, err := sharedjwt.GenerateAccessToken(c.jwt, u.ID, u.RoleNames)
	if err != nil {
		return nil, fmt.Errorf("generate access token: %w", err)
	}
	refresh, err := sharedjwt.GenerateRefreshToken(c.jwt, u.ID)
	if err != nil {
		return nil, fmt.Errorf("generate refresh token: %w", err)
	}
	_ = c.tokens.SaveTokenData(ctx, &tokendomain.TokenData{
		ID:        uuid.Must(uuid.NewV7()).String(),
		UserID:    u.ID,
		JTI:       access.JTI,
		Kind:      string(tokendomain.KindAccess),
		ExpiresAt: access.ExpiresAt,
	})
	_ = c.tokens.SaveTokenData(ctx, &tokendomain.TokenData{
		ID:        uuid.Must(uuid.NewV7()).String(),
		UserID:    u.ID,
		JTI:       refresh.JTI,
		Kind:      string(tokendomain.KindRefresh),
		ExpiresAt: refresh.ExpiresAt,
	})
	return &TokenPairOutput{AccessToken: access.Token, RefreshToken: refresh.Token, TokenType: "Bearer"}, nil
}
