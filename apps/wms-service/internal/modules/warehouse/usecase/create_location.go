package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/warehouse/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *Command) CreateWarehouseLocation(ctx context.Context, in domain.CreateWarehouseLocationInput) (*domain.WarehouseLocationOutput, error) {
	actorID := cserver.UserIDFromCtx(ctx)
	code, err := c.counter.NextCode(ctx, in.OrgID, "WL")
	if err != nil {
		return nil, err
	}
	var remarkPtr *string
	if in.Remark != "" {
		r := in.Remark
		remarkPtr = &r
	}
	wl := domain.NewWarehouseLocation(in.OrgID, in.WarehouseZoneID, in.Name, code, in.RowNo, in.ColumnNo, in.LevelNo, remarkPtr, actorID)
	saved, err := c.locRepo.InsertWarehouseLocation(ctx, &wl)
	if err != nil {
		return nil, err
	}
	return domain.ToLocationOutput(saved), nil
}
