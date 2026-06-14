package usecase

import (
	"context"
	"time"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *command) DeleteOrganization(ctx context.Context, id string) (*domain.Organization, error) {
	result, err := c.repo.RetryUpdateOrganization(ctx, id, func(org *domain.Organization) error {
		now := time.Now().UTC()
		org.DeletedAt = &now
		actorID := cserver.UserIDFromCtx(ctx)
		org.UpdatedByID = &actorID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
