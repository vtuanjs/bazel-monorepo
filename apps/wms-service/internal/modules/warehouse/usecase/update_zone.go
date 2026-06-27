package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/warehouse/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *Command) UpdateWarehouseZone(ctx context.Context, in domain.UpdateWarehouseZoneInput) (*domain.WarehouseZoneOutput, error) {
	result, err := c.zoneRepo.RetryUpdateWarehouseZone(ctx, in.ID, in.OrgID, func(wz *domain.WarehouseZone) error {
		wz.Name = in.Name
		wz.TotalRows = in.TotalRows
		wz.TotalColumns = in.TotalColumns
		wz.TotalLevels = in.TotalLevels
		if in.Remark != "" {
			r := in.Remark
			wz.Remark = &r
		} else {
			wz.Remark = nil
		}
		actorID := cserver.UserIDFromCtx(ctx)
		wz.UpdatedByID = &actorID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToZoneOutput(result), nil
}
