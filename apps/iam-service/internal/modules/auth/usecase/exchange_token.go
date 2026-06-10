package usecase

import (
	"context"
	"fmt"

	authdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/auth/domain"
	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
	tokendomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	sharedjwt "github.com/vtuanjsorg/monorepo/libs/go/jwt"
)

func (c *command) ExchangeToken(ctx context.Context, in authdomain.ExchangeTokenInput) (*authdomain.ExchangeTokenOutput, error) {
	parsed, err := sharedjwt.ParseJTI(c.jwt.Secret, in.AccessToken)
	if err != nil {
		return nil, errs.NewUnauthorizedError("INVALID_ACCESS_TOKEN", "invalid access token", nil)
	}
	userID := parsed.UserID
	db := c.getDB(ctx)

	org, err := c.orgq.GetOrganizationByCode(ctx, db, orgdb.GetOrganizationByCodeParams{Code: in.OrgCode})
	if err != nil {
		return nil, errs.NewNotFoundError("ORG_NOT_FOUND", "organization not found", nil)
	}

	member, err := c.orgq.GetOrgMemberByUserAndOrg(ctx, db, orgdb.GetOrgMemberByUserAndOrgParams{
		UserID: userID,
		OrgID:  org.ID,
	})
	if err != nil {
		return nil, errs.NewForbiddenError("ORG_MEMBER_NOT_FOUND", "not a member of this organization", nil)
	}

	role, err := c.orgq.GetOrgRoleByID(ctx, db, orgdb.GetOrgRoleByIDParams{ID: member.RoleID})
	if err != nil {
		return nil, fmt.Errorf("get org role: %w", err)
	}

	access, err := sharedjwt.GenerateAccessToken(c.jwt, sharedjwt.AccessTokenInput{
		UserID:  userID,
		OrgID:   org.ID,
		OrgCode: org.Code,
		OrgRole: role.Name,
	})
	if err != nil {
		return nil, fmt.Errorf("generate access token: %w", err)
	}
	refresh, err := sharedjwt.GenerateRefreshToken(c.jwt, userID)
	if err != nil {
		return nil, fmt.Errorf("generate refresh token: %w", err)
	}

	at := tokendomain.New(userID, access.JTI, tokendomain.KindAccess, access.ExpiresAt)
	rt := tokendomain.New(userID, refresh.JTI, tokendomain.KindRefresh, refresh.ExpiresAt)
	_ = c.tokens.SaveToken(ctx, &at)
	_ = c.tokens.SaveToken(ctx, &rt)

	return &authdomain.ExchangeTokenOutput{
		AccessToken:           access.Token,
		AccessTokenExpiresAt:  access.ExpiresAt.UnixMilli(),
		RefreshToken:          refresh.Token,
		RefreshTokenExpiresAt: refresh.ExpiresAt.UnixMilli(),
	}, nil
}
