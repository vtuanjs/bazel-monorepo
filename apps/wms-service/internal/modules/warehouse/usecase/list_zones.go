package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/warehouse/domain"
	warehousedb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/warehouse/repository/db"
)

func (q *Query) ListWarehouseZones(ctx context.Context, in domain.ListWarehouseZonesInput) ([]domain.WarehouseZoneOutput, int32, error) {
	db := q.getDB(ctx)

	total, err := q.q.CountWarehouseZones(ctx, db, warehousedb.CountWarehouseZonesParams{OrgID: in.OrgID})
	if err != nil {
		return nil, 0, err
	}

	rows, err := q.q.ListWarehouseZones(ctx, db, warehousedb.ListWarehouseZonesParams{
		OrgID: in.OrgID,
		Lmt:   in.Limit,
		Off:   in.Offset,
	})
	if err != nil {
		return nil, 0, err
	}

	out := make([]domain.WarehouseZoneOutput, len(rows))
	for i, row := range rows {
		out[i] = zoneListRowToOutput(row)
	}
	return out, int32(total), nil
}
