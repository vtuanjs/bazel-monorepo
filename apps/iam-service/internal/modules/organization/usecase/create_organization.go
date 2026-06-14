package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *command) CreateOrganization(ctx context.Context, input domain.CreateOrganizationInput) (*domain.Organization, error) {
	org := domain.NewOrganization(input)
	actorID := cserver.UserIDFromCtx(ctx)
	org.CreatedByID = &actorID
	org.OwnerID = &actorID
	return c.repo.InsertOrganization(ctx, &org)
}
