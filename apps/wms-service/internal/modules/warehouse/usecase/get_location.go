package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/warehouse/domain"
	warehousedb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/warehouse/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func (q *Query) GetWarehouseLocation(ctx context.Context, id, orgID string) (*domain.WarehouseLocationOutput, error) {
	row, err := q.q.GetWarehouseLocationByID(ctx, q.getDB(ctx), warehousedb.GetWarehouseLocationByIDParams{
		ID:    id,
		OrgID: orgID,
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("WAREHOUSE_LOCATION_NOT_FOUND", "warehouse location not found", nil)
	}
	return locationRowToOutput(*row), nil
}
