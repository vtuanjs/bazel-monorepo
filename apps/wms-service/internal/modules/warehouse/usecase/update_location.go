package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/warehouse/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *Command) UpdateWarehouseLocation(ctx context.Context, in domain.UpdateWarehouseLocationInput) (*domain.WarehouseLocationOutput, error) {
	result, err := c.locRepo.RetryUpdateWarehouseLocation(ctx, in.ID, in.OrgID, func(wl *domain.WarehouseLocation) error {
		wl.Name = in.Name
		wl.RowNo = in.RowNo
		wl.ColumnNo = in.ColumnNo
		wl.LevelNo = in.LevelNo
		if in.Remark != "" {
			r := in.Remark
			wl.Remark = &r
		} else {
			wl.Remark = nil
		}
		actorID := cserver.UserIDFromCtx(ctx)
		wl.UpdatedByID = &actorID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToLocationOutput(result), nil
}
