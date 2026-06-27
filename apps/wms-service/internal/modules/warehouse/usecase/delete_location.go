package usecase

import (
	"context"
	"time"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/warehouse/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *Command) DeleteWarehouseLocation(ctx context.Context, in domain.DeleteWarehouseLocationInput) error {
	_, err := c.locRepo.RetryUpdateWarehouseLocation(ctx, in.ID, in.OrgID, func(wl *domain.WarehouseLocation) error {
		now := time.Now()
		wl.DeletedAt = &now
		actorID := cserver.UserIDFromCtx(ctx)
		wl.UpdatedByID = &actorID
		return nil
	})
	return err
}
