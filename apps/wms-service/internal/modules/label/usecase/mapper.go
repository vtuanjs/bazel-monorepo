package usecase

import (
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/label/domain"
	labeldb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/label/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func rowToOutput(row labeldb.Label) *domain.LabelOutput {
	return &domain.LabelOutput{
		ID:        row.ID,
		OrgID:     row.OrgID,
		Name:      row.Name,
		Code:      row.Code,
		Color:     val.DerefStr(row.Color, ""),
		Remark:    val.DerefStr(row.Remark, ""),
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}

func listRowToOutput(row labeldb.Label) domain.LabelOutput {
	return domain.LabelOutput{
		ID:        row.ID,
		OrgID:     row.OrgID,
		Name:      row.Name,
		Code:      row.Code,
		Color:     val.DerefStr(row.Color, ""),
		Remark:    val.DerefStr(row.Remark, ""),
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}
