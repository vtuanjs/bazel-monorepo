package usecase

import (
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/point/domain"
	pgdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/point/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func rowToOutput(row pgdb.Point) *domain.PointOutput {
	return &domain.PointOutput{
		ID:        row.ID,
		OrgID:     row.OrgID,
		Name:      row.Name,
		Code:      row.Code,
		Latitude:  val.DerefFloat64(row.Latitude, 0),
		Longitude: val.DerefFloat64(row.Longitude, 0),
		Address:   val.DerefStr(row.Address, ""),
		Remark:    val.DerefStr(row.Remark, ""),
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}

func listRowToOutput(row pgdb.Point) domain.PointOutput {
	return domain.PointOutput{
		ID:        row.ID,
		OrgID:     row.OrgID,
		Name:      row.Name,
		Code:      row.Code,
		Latitude:  val.DerefFloat64(row.Latitude, 0),
		Longitude: val.DerefFloat64(row.Longitude, 0),
		Address:   val.DerefStr(row.Address, ""),
		Remark:    val.DerefStr(row.Remark, ""),
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}
