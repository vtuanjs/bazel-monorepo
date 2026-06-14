package usecase

import (
	"context"
	"time"

	"github.com/vtuanjsorg/monorepo/apps/iam-service/internal/constants"
	authdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/auth/domain"
	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
	userdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func (c *command) LoginByCode(ctx context.Context, code string) (*authdomain.LoginByCodeOutput, error) {
	uc, err := c.users.FindCode(ctx, code, userdomain.CodeKindLoginCode)
	if err != nil {
		return nil, errs.NewNotFoundError("USER_CODE_NOT_FOUND", "code not found or expired", nil)
	}
	if uc.UsedAt != nil {
		return nil, errs.NewConflictError("USER_CODE_ALREADY_USED", "code already used", nil)
	}
	if time.Now().UTC().After(uc.ExpiresAt) {
		return nil, errs.NewNotFoundError("USER_CODE_NOT_FOUND", "code not found or expired", nil)
	}
	_ = c.users.MarkCodeUsed(ctx, uc.ID)

	u, err := c.users.GetUserByID(ctx, uc.UserID)
	if err != nil {
		return nil, err
	}
	pair, err := c.issueTokenPair(ctx, u)
	if err != nil {
		return nil, err
	}

	var orgs []authdomain.OrgSummary
	if val.DerefStr(u.Role, "") == string(constants.RoleUser) {
		db := c.getDB(ctx)
		rows, _ := c.orgq.ListOrganizationsByUserID(ctx, db, orgdb.ListOrganizationsByUserIDParams{UserID: u.ID})
		orgs = make([]authdomain.OrgSummary, 0, len(rows))
		for _, r := range rows {
			orgs = append(orgs, authdomain.OrgSummary{
				ID:      r.ID,
				Name:    r.Name,
				Code:    r.Code,
				LogoURL: val.DerefStr(r.LogoUrl, ""),
			})
		}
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
