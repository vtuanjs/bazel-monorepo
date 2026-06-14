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
	stored.Revoke()
	_ = c.tokens.SaveToken(ctx, stored)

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
		if err != nil {
			return nil, errs.NewForbiddenError("ORG_MEMBER_NOT_FOUND", "not a member of this organization", nil)
		}
		role, err := c.orgq.GetOrgRoleByID(ctx, db, orgdb.GetOrgRoleByIDParams{ID: member.RoleID})
		if err != nil {
			return nil, fmt.Errorf("get org role: %w", err)
		}
		tokenInput.OrgRole = role.Name
	} else {
		tokenInput.Role = val.DerefStr(u.Role, "")
	}

	pair, err := c.issueTokenPairFromInput(ctx, tokenInput)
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
