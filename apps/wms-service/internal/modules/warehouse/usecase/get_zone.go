package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/warehouse/domain"
	warehousedb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/warehouse/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func (q *Query) GetWarehouseZone(ctx context.Context, id, orgID string) (*domain.WarehouseZoneOutput, error) {
	row, err := q.q.GetWarehouseZoneByID(ctx, q.getDB(ctx), warehousedb.GetWarehouseZoneByIDParams{
		ID:    id,
		OrgID: orgID,
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("WAREHOUSE_ZONE_NOT_FOUND", "warehouse zone not found", nil)
	}
	return zoneRowToOutput(*row), nil
}
