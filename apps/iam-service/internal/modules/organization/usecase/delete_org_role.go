package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *Command) DeleteOrgRole(ctx context.Context, orgID, roleID string) (*domain.OrgRole, error) {
	role, err := c.repo.GetOrgRoleByIDForWrite(ctx, orgID, roleID)
	if err != nil {
		return nil, err
	}
	if err := role.ValidateDelete(); err != nil {
		return nil, err
	}
	return c.repo.SoftDeleteOrgRole(ctx, orgID, roleID, cserver.UserIDFromCtx(ctx))
}
