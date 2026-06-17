package usecase

import (
	"context"
	"fmt"

	authdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/auth/domain"
	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
	tokendomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	sharedjwt "github.com/vtuanjsorg/monorepo/libs/go/jwt"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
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

	u, err := c.users.GetUserByID(ctx, parsed.UserID)
	if err != nil {
		return nil, errs.NewNotFoundError("USER_NOT_FOUND", "user not found", nil)
	}

	tokenInput := sharedjwt.AccessTokenInput{
		UserID:  parsed.UserID,
		OrgID:   parsed.OrgID,
		OrgCode: parsed.OrgCode,
	}
	if parsed.OrgID != "" {
		// Re-fetch the current org role so role changes take effect on next refresh.
		db := c.getDB(ctx)
		member, err := c.orgq.GetOrgMemberByUserAndOrg(ctx, db, orgdb.GetOrgMemberByUserAndOrgParams{
			UserID: parsed.UserID,
			OrgID:  parsed.OrgID,
		})
		if err != nil || member == nil {
			return nil, errs.NewForbiddenError("ORG_MEMBER_NOT_FOUND", "not a member of this organization", nil)
		}
		roleNames, err := c.orgq.ListRoleNamesByMember(ctx, db, orgdb.ListRoleNamesByMemberParams{OrgMemberID: member.ID})
		if err != nil {
			return nil, fmt.Errorf("list org role names: %w", err)
		}
		tokenInput.OrgRoles = roleNames
	} else {
		tokenInput.Role = val.DerefStr(u.Role, "")
	}

	access, err := sharedjwt.GenerateAccessToken(c.jwt, tokenInput)
	if err != nil {
		return nil, fmt.Errorf("generate access token: %w", err)
	}
	refresh, err := sharedjwt.GenerateRefreshToken(c.jwt, sharedjwt.AccessTokenInput{
		UserID:  tokenInput.UserID,
		OrgID:   tokenInput.OrgID,
		OrgCode: tokenInput.OrgCode,
	})
	if err != nil {
		return nil, fmt.Errorf("generate refresh token: %w", err)
	}

	stored.JTI = refresh.JTI
	stored.ExpiresAt = refresh.ExpiresAt
	_ = c.tokens.SaveToken(ctx, stored)

	return &authdomain.GenerateTokenOutput{
		AccessToken:           access.Token,
		AccessTokenExpiresAt:  access.ExpiresAt.UnixMilli(),
		RefreshToken:          refresh.Token,
		RefreshTokenExpiresAt: refresh.ExpiresAt.UnixMilli(),
	}, nil
}
