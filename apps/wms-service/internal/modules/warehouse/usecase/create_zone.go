package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/warehouse/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *Command) CreateWarehouseZone(ctx context.Context, in domain.CreateWarehouseZoneInput) (*domain.WarehouseZoneOutput, error) {
	actorID := cserver.UserIDFromCtx(ctx)
	code, err := c.counter.NextCode(ctx, in.OrgID, "WZ")
	if err != nil {
		return nil, err
	}
	var remarkPtr *string
	if in.Remark != "" {
		r := in.Remark
		remarkPtr = &r
	}
	wz := domain.NewWarehouseZone(in.OrgID, in.Name, code, remarkPtr, in.TotalRows, in.TotalColumns, in.TotalLevels, actorID)
	saved, err := c.zoneRepo.InsertWarehouseZone(ctx, &wz)
	if err != nil {
		return nil, err
	}
	return domain.ToZoneOutput(saved), nil
}
