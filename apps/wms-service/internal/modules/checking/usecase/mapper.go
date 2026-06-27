package usecase

import (
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/checking/domain"
	checkdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/checking/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func rowToOutput(row checkdb.Checking) *domain.CheckingOutput {
	return &domain.CheckingOutput{
		ID:           row.ID,
		OrgID:        row.OrgID,
		Code:         row.Code,
		Status:       domain.CheckingStatus(row.Status),
		VehiclePlate: val.DerefStr(row.VehiclePlate, ""),
		DriverName:   val.DerefStr(row.DriverName, ""),
		DriverPhone:  val.DerefStr(row.DriverPhone, ""),
		DriverIDNo:   val.DerefStr(row.DriverIDNo, ""),
		ScheduledAt:  row.ScheduledAt,
		CheckedAt:    row.CheckedAt,
		Remark:       val.DerefStr(row.Remark, ""),
		CreatedAt:    row.CreatedAt,
		UpdatedAt:    row.UpdatedAt,
	}
}

func listRowToOutput(row checkdb.Checking) domain.CheckingOutput {
	return domain.CheckingOutput{
		ID:           row.ID,
		OrgID:        row.OrgID,
		Code:         row.Code,
		Status:       domain.CheckingStatus(row.Status),
		VehiclePlate: val.DerefStr(row.VehiclePlate, ""),
		DriverName:   val.DerefStr(row.DriverName, ""),
		DriverPhone:  val.DerefStr(row.DriverPhone, ""),
		DriverIDNo:   val.DerefStr(row.DriverIDNo, ""),
		ScheduledAt:  row.ScheduledAt,
		CheckedAt:    row.CheckedAt,
		Remark:       val.DerefStr(row.Remark, ""),
		CreatedAt:    row.CreatedAt,
		UpdatedAt:    row.UpdatedAt,
	}
}
