package usecase

import (
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/warehouse/domain"
	warehousedb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/warehouse/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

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
		Remark:          val.DerefStr(row.Remark, ""),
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
		Remark:          val.DerefStr(row.Remark, ""),
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
	}
}
