package usecase

import (
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/partner/domain"
	partnerdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/partner/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func rowToOutput(row partnerdb.Partner) *domain.PartnerOutput {
	return &domain.PartnerOutput{
		ID:          row.ID,
		OrgID:       row.OrgID,
		Name:        row.Name,
		Code:        row.Code,
		PartnerType: domain.PartnerType(row.PartnerType),
		Phone:       val.DerefStr(row.Phone, ""),
		Email:       val.DerefStr(row.Email, ""),
		Address:     val.DerefStr(row.Address, ""),
		TaxCode:     val.DerefStr(row.TaxCode, ""),
		Remark:      val.DerefStr(row.Remark, ""),
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}
}

func listRowToOutput(row partnerdb.Partner) domain.PartnerOutput {
	return domain.PartnerOutput{
		ID:          row.ID,
		OrgID:       row.OrgID,
		Name:        row.Name,
		Code:        row.Code,
		PartnerType: domain.PartnerType(row.PartnerType),
		Phone:       val.DerefStr(row.Phone, ""),
		Email:       val.DerefStr(row.Email, ""),
		Address:     val.DerefStr(row.Address, ""),
		TaxCode:     val.DerefStr(row.TaxCode, ""),
		Remark:      val.DerefStr(row.Remark, ""),
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}
}
