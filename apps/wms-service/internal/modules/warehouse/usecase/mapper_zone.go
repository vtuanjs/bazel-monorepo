package usecase

import (
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/warehouse/domain"
	warehousedb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/warehouse/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func zoneRowToOutput(row warehousedb.WarehouseZone) *domain.WarehouseZoneOutput {
	return &domain.WarehouseZoneOutput{
		ID:           row.ID,
		OrgID:        row.OrgID,
		Name:         row.Name,
		Code:         row.Code,
		Remark:       val.DerefStr(row.Remark, ""),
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
		Remark:       val.DerefStr(row.Remark, ""),
		TotalRows:    row.TotalRows,
		TotalColumns: row.TotalColumns,
		TotalLevels:  row.TotalLevels,
		CreatedAt:    row.CreatedAt,
		UpdatedAt:    row.UpdatedAt,
	}
}
