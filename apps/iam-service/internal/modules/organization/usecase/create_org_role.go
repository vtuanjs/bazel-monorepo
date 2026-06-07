package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
)

func (c *Command) CreateOrgRole(ctx context.Context, input domain.CreateOrgRoleInput) (*domain.OrgRole, error) {
	return c.repo.CreateOrgRole(ctx, input)
}
