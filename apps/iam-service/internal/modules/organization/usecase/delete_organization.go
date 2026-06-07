package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
)

func (c *Command) DeleteOrganization(ctx context.Context, id string, deletedByID string) (*domain.Organization, error) {
	return c.repo.SoftDeleteOrganization(ctx, id, deletedByID)
}
