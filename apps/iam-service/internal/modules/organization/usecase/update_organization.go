package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *Command) UpdateOrganization(ctx context.Context, input domain.UpdateOrganizationInput) (*domain.Organization, error) {
	if _, err := c.repo.GetOrganizationByIDForWrite(ctx, input.ID); err != nil {
		return nil, err
	}
	input.UpdatedByID = cserver.UserIDFromCtx(ctx)
	return c.repo.UpdateOrganization(ctx, input)
}
