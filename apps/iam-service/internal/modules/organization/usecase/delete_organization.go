package usecase

import (
	"context"
	"time"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *command) DeleteOrganization(ctx context.Context, id string) (*domain.Organization, error) {
	org, err := c.repo.GetOrganizationByIDForCmd(ctx, id)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	org.DeletedAt = &now
	actorID := cserver.UserIDFromCtx(ctx)
	org.UpdatedByID = &actorID
	return c.repo.SaveOrganization(ctx, org)
}
