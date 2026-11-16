package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/warehouse/domain"
	warehousedb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/warehouse/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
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

func zoneRowToOutput(row warehousedb.WarehouseZone) *domain.WarehouseZoneOutput {
	return &domain.WarehouseZoneOutput{
		ID:           row.ID,
		OrgID:        row.OrgID,
		Name:         row.Name,
		Code:         row.Code,
		Remark:       val.DerefStr(row.Remark),
		TotalRows:    row.TotalRows,
		TotalColumns: row.TotalColumns,
		TotalLevels:  row.TotalLevels,
		CreatedAt:    row.CreatedAt,
		UpdatedAt:    row.UpdatedAt,
	}
}

func zoneListRowToOutput(row warehousedb.WarehouseZone) domain.WarehouseZoneOutput {
	return domain.WarehouseZoneOutput{
		ID:           row.ID,
		OrgID:        row.OrgID,
		Name:         row.Name,
		Code:         row.Code,
		Remark:       val.DerefStr(row.Remark),
		TotalRows:    row.TotalRows,
		TotalColumns: row.TotalColumns,
		TotalLevels:  row.TotalLevels,
		CreatedAt:    row.CreatedAt,
		UpdatedAt:    row.UpdatedAt,
	}
}

func locationRowToOutput(row warehousedb.WarehouseLocation) *domain.WarehouseLocationOutput {
	return &domain.WarehouseLocationOutput{
		ID:              row.ID,
		OrgID:           row.OrgID,
		WarehouseZoneID: row.WarehouseZoneID,
		Name:            row.Name,
		Code:            row.Code,
		RowNo:           row.RowNo,
		ColumnNo:        row.ColumnNo,
		LevelNo:         row.LevelNo,
		Remark:          val.DerefStr(row.Remark),
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
	}
}

func locationListRowToOutput(row warehousedb.WarehouseLocation) domain.WarehouseLocationOutput {
	return domain.WarehouseLocationOutput{
		ID:              row.ID,
		OrgID:           row.OrgID,
		WarehouseZoneID: row.WarehouseZoneID,
		Name:            row.Name,
		Code:            row.Code,
		RowNo:           row.RowNo,
		ColumnNo:        row.ColumnNo,
		LevelNo:         row.LevelNo,
		Remark:          val.DerefStr(row.Remark),
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
	}
}
