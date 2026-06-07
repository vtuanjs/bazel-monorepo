package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
)

func (c *Command) DeleteOrgRole(ctx context.Context, orgID, roleID string, deletedByID string) (*domain.OrgRole, error) {
	role, err := c.repo.GetOrgRoleByID(ctx, orgID, roleID)
	if err != nil {
		return nil, err
	}
	if role.IsSystem {
		return nil, domain.ErrOrgRoleIsSystem
	}
	return c.repo.SoftDeleteOrgRole(ctx, orgID, roleID, deletedByID)
}
