package usecase

import (
	"context"
	"fmt"

	authdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/auth/domain"
	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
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
	if err != nil || org == nil {
		return nil, errs.NewNotFoundError("ORG_NOT_FOUND", "organization not found", nil)
	}

	member, err := c.orgq.GetOrgMemberByUserAndOrg(ctx, db, orgdb.GetOrgMemberByUserAndOrgParams{
		UserID: userID,
		OrgID:  org.ID,
	})
	if err != nil || member == nil {
		return nil, errs.NewForbiddenError("ORG_MEMBER_NOT_FOUND", "not a member of this organization", nil)
	}

	roleIDs, err := c.orgq.ListRoleIDsByMember(ctx, db, orgdb.ListRoleIDsByMemberParams{OrgMemberID: member.ID})
	if err != nil {
		return nil, fmt.Errorf("list org role ids: %w", err)
	}

	pair, err := c.issueTokenPairFromInput(ctx, sharedjwt.AccessTokenInput{
		UserID:   userID,
		Role:     parsed.Role,
		OrgID:    org.ID,
		OrgCode:  org.Code,
		OrgRoles: roleIDs,
	})
	if err != nil {
		return nil, err
	}

	return &authdomain.ExchangeTokenOutput{
		AccessToken:           pair.AccessToken,
		AccessTokenExpiresAt:  pair.AccessExpiry.UnixMilli(),
		RefreshToken:          pair.RefreshToken,
		RefreshTokenExpiresAt: pair.RefreshExpiry.UnixMilli(),
	}, nil
}
