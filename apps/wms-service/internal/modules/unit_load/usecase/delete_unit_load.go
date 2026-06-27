package usecase

import (
	"context"
	"time"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/unit_load/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

// DeleteUnitLoad soft-deletes a unit load by setting deleted_at.
func (c *Command) DeleteUnitLoad(ctx context.Context, input domain.DeleteUnitLoadInput) error {
	_, err := c.repo.RetryUpdateUnitLoad(ctx, input.ID, func(ul *domain.UnitLoad) error {
		actorID := cserver.UserIDFromCtx(ctx)
		now := time.Now().UTC()
		ul.DeletedAt = &now
		ul.UpdatedByID = &actorID
		ul.Version = input.Version
		return nil
	})
	return err
}
