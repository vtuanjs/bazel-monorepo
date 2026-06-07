package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
)

func (c *Command) UpdateOrganization(ctx context.Context, input domain.UpdateOrganizationInput) (*domain.Organization, error) {
	return c.repo.UpdateOrganization(ctx, input)
}
