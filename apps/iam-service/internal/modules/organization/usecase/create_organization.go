package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *Command) CreateOrganization(ctx context.Context, input domain.CreateOrganizationInput) (*domain.Organization, error) {
	input.CreatedByID = cserver.UserIDFromCtx(ctx)
	return c.repo.CreateOrganization(ctx, input)
}
