package usecase

import (
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/product/domain"
	productdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/product/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func pgRowToOutput(row productdb.ProductGroup) *domain.ProductGroupOutput {
	return &domain.ProductGroupOutput{
		ID:        row.ID,
		OrgID:     row.OrgID,
		Name:      row.Name,
		Code:      row.Code,
		Remark:    val.DerefStr(row.Remark, ""),
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}

func pgListRowToOutput(row productdb.ProductGroup) domain.ProductGroupOutput {
	return domain.ProductGroupOutput{
		ID:        row.ID,
		OrgID:     row.OrgID,
		Name:      row.Name,
		Code:      row.Code,
		Remark:    val.DerefStr(row.Remark, ""),
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}
