package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
)

func (c *Command) CreateOrganization(ctx context.Context, input domain.CreateOrganizationInput) (*domain.Organization, error) {
	return c.repo.CreateOrganization(ctx, input)
}
