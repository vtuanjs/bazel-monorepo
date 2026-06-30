package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func (c *command) UpdateOrganization(ctx context.Context, input domain.UpdateOrganizationInput) (*domain.Organization, error) {
	result, err := c.repo.RetryUpdateOrganization(ctx, input.ID, func(org *domain.Organization) error {
		org.Name = input.Name
		org.LogoURL = val.PtrStr(input.LogoURL)
		org.Address = val.PtrStr(input.Address)
		org.Metadata = val.PtrStr(input.Metadata)
		if input.Apps != nil {
			org.Apps = input.Apps
		}
		actorID := cserver.UserIDFromCtx(ctx)
		org.UpdatedByID = &actorID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
