package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/warehouse/domain"
	warehousedb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/warehouse/repository/db"
)

func (q *Query) ListWarehouseLocations(ctx context.Context, in domain.ListWarehouseLocationsInput) ([]domain.WarehouseLocationOutput, int32, error) {
	db := q.getDB(ctx)

	var zoneID *string
	if in.WarehouseZoneID != "" {
		zoneID = &in.WarehouseZoneID
	}

	total, err := q.q.CountWarehouseLocations(ctx, db, warehousedb.CountWarehouseLocationsParams{
		OrgID:           in.OrgID,
		WarehouseZoneID: zoneID,
	})
	if err != nil {
		return nil, 0, err
	}

	rows, err := q.q.ListWarehouseLocations(ctx, db, warehousedb.ListWarehouseLocationsParams{
		OrgID:           in.OrgID,
		WarehouseZoneID: zoneID,
		Lmt:             in.Limit,
		Off:             in.Offset,
	})
	if err != nil {
		return nil, 0, err
	}

	out := make([]domain.WarehouseLocationOutput, len(rows))
	for i, row := range rows {
		out[i] = locationListRowToOutput(row)
	}
	return out, int32(total), nil
}
