package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *Command) DeleteOrganization(ctx context.Context, id string) (*domain.Organization, error) {
	if _, err := c.repo.GetOrganizationByIDForWrite(ctx, id); err != nil {
		return nil, err
	}
	return c.repo.SoftDeleteOrganization(ctx, id, cserver.UserIDFromCtx(ctx))
}
