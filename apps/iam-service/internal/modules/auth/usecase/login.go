package usecase

import (
	"context"
	"time"

	"github.com/vtuanjsorg/monorepo/apps/iam-service/internal/constants"
	authdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/auth/domain"
	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
	userdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	sharedcrypto "github.com/vtuanjsorg/monorepo/libs/go/crypto"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func (c *command) Login(ctx context.Context, in authdomain.LoginInput) (*authdomain.LoginOutput, error) {
	u, err := c.users.FindByEmail(ctx, in.Username)
	if err != nil {
		return nil, errs.NewUnauthorizedError("USER_INVALID_CREDENTIALS", "invalid credentials", nil)
	}
	if !u.IsActive() {
		return nil, errs.NewForbiddenError("USER_ACCOUNT_NOT_ACTIVE", "account is not active", nil)
	}
	if err := sharedcrypto.Verify(in.Password, u.Password); err != nil {
		return nil, errs.NewUnauthorizedError("USER_INVALID_CREDENTIALS", "invalid credentials", nil)
	}
	uc := userdomain.NewLoginCode(u.ID, time.Now().UTC())
	_ = c.users.SaveCode(ctx, &uc)
	return &authdomain.LoginOutput{
		Code:    uc.Code,
		Expired: uc.ExpiresAt.UnixMilli(),
	}, nil
}

func (c *command) LoginByCode(ctx context.Context, code string) (*authdomain.LoginByCodeOutput, error) {
	uc, err := c.users.FindCode(ctx, code, userdomain.CodeKindLoginCode)
	if err != nil {
		if errs.IsNotFoundError(err) {
			return nil, errs.NewNotFoundError("USER_CODE_NOT_FOUND", "code not found or expired", nil)
		}
		return nil, err
	}
	if err := uc.Validate(time.Now().UTC()); err != nil {
		return nil, err
	}
	// Atomic consume before issuing tokens: a code can log in only once, even
	// under concurrent requests.
	if err := c.users.MarkCodeUsed(ctx, uc.ID); err != nil {
		return nil, err
	}

	u, err := c.users.GetUserByID(ctx, uc.UserID)
	if err != nil {
		return nil, err
	}
	pair, err := c.issueTokenPair(ctx, u)
	if err != nil {
		return nil, err
	}

	var orgs []authdomain.OrgSummary
	if string(u.Role) == string(constants.RoleUser) {
		db := c.getDB(ctx)
		rows, _ := c.orgq.ListOrganizationsByUserID(ctx, db, orgdb.ListOrganizationsByUserIDParams{UserID: u.ID})
		orgs = make([]authdomain.OrgSummary, 0, len(rows))
		for _, r := range rows {
			orgs = append(orgs, authdomain.OrgSummary{
				ID:      r.ID,
				Name:    r.Name,
				Code:    r.Code,
				LogoURL: val.DerefStr(r.LogoUrl),
			})
		}
	}

	return &authdomain.LoginByCodeOutput{
		ID:                  u.ID,
		Name:                u.Name,
		Email:               u.Email,
		Token:               pair.AccessToken,
		Expired:             pair.AccessExpiry.UnixMilli(),
		Role:                string(u.Role),
		ChangePassRequired:  u.ChangePassRequired,
		RefreshToken:        pair.RefreshToken,
		RefreshTokenExpired: pair.RefreshExpiry.UnixMilli(),
		Orgs:                orgs,
	}, nil
}

func (c *command) DirectLogin(ctx context.Context, in authdomain.LoginInput) (*authdomain.DirectLoginOutput, error) {
	u, err := c.users.FindByEmail(ctx, in.Username)
	if err != nil {
		return nil, errs.NewUnauthorizedError("USER_INVALID_CREDENTIALS", "invalid credentials", nil)
	}
	if !u.IsActive() {
		return nil, errs.NewForbiddenError("USER_ACCOUNT_NOT_ACTIVE", "account is not active", nil)
	}
	if err := sharedcrypto.Verify(in.Password, u.Password); err != nil {
		return nil, errs.NewUnauthorizedError("USER_INVALID_CREDENTIALS", "invalid credentials", nil)
	}
	pair, err := c.issueTokenPair(ctx, u)
	if err != nil {
		return nil, err
	}

	var orgs []authdomain.OrgSummary
	if string(u.Role) == string(constants.RoleUser) {
		db := c.getDB(ctx)
		rows, _ := c.orgq.ListOrganizationsByUserID(ctx, db, orgdb.ListOrganizationsByUserIDParams{UserID: u.ID})
		orgs = make([]authdomain.OrgSummary, 0, len(rows))
		for _, r := range rows {
			orgs = append(orgs, authdomain.OrgSummary{
				ID:      r.ID,
				Name:    r.Name,
				Code:    r.Code,
				LogoURL: val.DerefStr(r.LogoUrl),
			})
		}
	}

	return &authdomain.DirectLoginOutput{
		ID:                  u.ID,
		Name:                u.Name,
		Email:               u.Email,
		Token:               pair.AccessToken,
		Expired:             pair.AccessExpiry.UnixMilli(),
		Role:                string(u.Role),
		ChangePassRequired:  u.ChangePassRequired,
		RefreshToken:        pair.RefreshToken,
		RefreshTokenExpired: pair.RefreshExpiry.UnixMilli(),
		Orgs:                orgs,
	}, nil
}
