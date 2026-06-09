package usecase

import (
	"context"
	"time"

	authdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/auth/domain"
	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
	userdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func (c *command) LoginByCode(ctx context.Context, code string) (*authdomain.LoginByCodeOutput, error) {
	uc, err := c.users.FindCode(ctx, code, userdomain.CodeKindLoginCode)
	if err != nil {
		return nil, userdomain.ErrCodeNotFound
	}
	if uc.UsedAt != nil {
		return nil, userdomain.ErrCodeAlreadyUsed
	}
	if time.Now().UTC().After(uc.ExpiresAt) {
		return nil, userdomain.ErrCodeNotFound
	}
	_ = c.users.MarkCodeUsed(ctx, uc.ID)

	u, err := c.users.FindByID(ctx, uc.UserID)
	if err != nil {
		return nil, err
	}
	pair, err := c.issueTokenPair(ctx, u)
	if err != nil {
		return nil, err
	}

	db := c.getDB(ctx)
	rows, _ := c.orgq.ListOrganizationsByUserID(ctx, db, orgdb.ListOrganizationsByUserIDParams{UserID: u.ID})
	orgs := make([]authdomain.OrgSummary, 0, len(rows))
	for _, r := range rows {
		orgs = append(orgs, authdomain.OrgSummary{
			ID:      r.ID,
			Name:    r.Name,
			Code:    r.Code,
			LogoURL: val.DerefStr(r.LogoUrl, ""),
		})
	}

	return &authdomain.LoginByCodeOutput{
		ID:                  u.ID,
		Name:                u.Name,
		Email:               u.Email,
		Token:               pair.AccessToken,
		Expired:             pair.AccessExpiry.UnixMilli(),
		Role:                val.DerefStr(u.Role, ""),
		ChangePassRequired:  u.ChangePassRequired,
		RefreshToken:        pair.RefreshToken,
		RefreshTokenExpired: pair.RefreshExpiry.UnixMilli(),
		Orgs:                orgs,
	}, nil
}
