package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
)

func (c *Command) UpdateOrgRole(ctx context.Context, input domain.UpdateOrgRoleInput) (*domain.OrgRole, error) {
	return c.repo.UpdateOrgRole(ctx, input)
}
