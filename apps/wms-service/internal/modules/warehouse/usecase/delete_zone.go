package usecase

import (
	"context"
	"time"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/warehouse/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *Command) DeleteWarehouseZone(ctx context.Context, in domain.DeleteWarehouseZoneInput) error {
	_, err := c.zoneRepo.RetryUpdateWarehouseZone(ctx, in.ID, in.OrgID, func(wz *domain.WarehouseZone) error {
		now := time.Now()
		wz.DeletedAt = &now
		actorID := cserver.UserIDFromCtx(ctx)
		wz.UpdatedByID = &actorID
		return nil
	})
	return err
}
