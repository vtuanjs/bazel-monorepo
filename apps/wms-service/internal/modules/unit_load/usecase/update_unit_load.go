package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/unit_load/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

// UpdateUnitLoad updates the status and/or items of a unit load using
// optimistic concurrency control.
func (c *Command) UpdateUnitLoad(ctx context.Context, input domain.UpdateUnitLoadInput) (*domain.UnitLoadOutput, error) {
	result, err := c.repo.RetryUpdateUnitLoad(ctx, input.ID, func(ul *domain.UnitLoad) error {
		actorID := cserver.UserIDFromCtx(ctx)
		ul.Status = input.Status
		ul.Items = input.Items
		ul.UpdatedByID = &actorID
		ul.Version = input.Version
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(result), nil
}
