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
	if u.Locked {
		return nil, errs.NewForbiddenError("USER_ACCOUNT_BLOCKED", "account is blocked", nil)
	}
	if !u.IsActive() {
		return nil, errs.NewForbiddenError("USER_ACCOUNT_NOT_ACTIVE", "account is not active", nil)
	}

	tokenInput := sharedjwt.AccessTokenInput{
		UserID:  parsed.UserID,
		Role:    parsed.Role,
		OrgID:   parsed.OrgID,
		OrgCode: parsed.OrgCode,
	}
	if parsed.OrgID != "" {
		db := c.getDB(ctx)
		member, err := c.orgq.GetOrgMemberByUserAndOrg(ctx, db, orgdb.GetOrgMemberByUserAndOrgParams{
			UserID: parsed.UserID,
			OrgID:  parsed.OrgID,
		})
		if err != nil || member == nil {
			return nil, errs.NewForbiddenError("ORG_MEMBER_NOT_FOUND", "not a member of this organization", nil)
		}
		roleIDs, err := c.orgq.ListRoleIDsByMember(ctx, db, orgdb.ListRoleIDsByMemberParams{OrgMemberID: member.ID})
		if err != nil {
			return nil, fmt.Errorf("list org role ids: %w", err)
		}
		tokenInput.OrgRoles = roleIDs
	}

	access, err := sharedjwt.GenerateAccessToken(c.jwt, tokenInput)
	if err != nil {
		return nil, fmt.Errorf("generate access token: %w", err)
	}
	refresh, err := sharedjwt.GenerateRefreshToken(c.jwt, sharedjwt.AccessTokenInput{
		UserID:  tokenInput.UserID,
		Role:    tokenInput.Role,
		OrgID:   tokenInput.OrgID,
		OrgCode: tokenInput.OrgCode,
	})
	if err != nil {
		return nil, fmt.Errorf("generate refresh token: %w", err)
	}

	stored.Rotate(refresh.JTI, refresh.ExpiresAt)
	_ = c.tokens.SaveToken(ctx, stored)

	return &authdomain.GenerateTokenOutput{
		AccessToken:           access.Token,
		AccessTokenExpiresAt:  access.ExpiresAt.UnixMilli(),
		RefreshToken:          refresh.Token,
		RefreshTokenExpiresAt: refresh.ExpiresAt.UnixMilli(),
	}, nil
}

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

// Authenticate parses and signature-verifies a JWT access token on behalf of
// another service, returning its claims. It is the reusable counterpart of the
// inline parse the auth interceptor performs — IAM owns token validation, so
// callers never need the signing secret.
func (c *command) Authenticate(ctx context.Context, accessToken string) (*authdomain.AuthenticateOutput, error) {
	parsed, err := sharedjwt.ParseJTI(c.jwt.Secret, accessToken)
	if err != nil || parsed.Kind != "ACCESS" {
		return nil, errs.NewUnauthorizedError("INVALID_ACCESS_TOKEN", "invalid access token", nil)
	}

	return &authdomain.AuthenticateOutput{
		UserID:   parsed.UserID,
		JTI:      parsed.JTI,
		Role:     parsed.Role,
		OrgID:    parsed.OrgID,
		OrgCode:  parsed.OrgCode,
		OrgRoles: parsed.OrgRoles,
	}, nil
}

func (c *command) Logout(ctx context.Context, refreshToken string) error {
	parsed, err := sharedjwt.ParseJTI(c.jwt.Secret, refreshToken)
	if err != nil {
		return nil // best-effort, don't error on invalid token
	}
	if t, err := c.tokens.GetTokenByJTI(ctx, parsed.JTI); err == nil {
		t.Revoke()
		_ = c.tokens.SaveToken(ctx, t)
	}
	return nil
}
