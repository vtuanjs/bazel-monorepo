package usecase

import (
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/adjust_request/domain"
	adjustdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/adjust_request/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func headerRowToOutput(row adjustdb.AdjustRequest, itemRows []adjustdb.AdjustRequestItem) *domain.AdjustRequestOutput {
	items := make([]domain.AdjustRequestItemOutput, len(itemRows))
	for i, ir := range itemRows {
		items[i] = itemRowToOutput(ir)
	}
	return &domain.AdjustRequestOutput{
		ID:        row.ID,
		OrgID:     row.OrgID,
		Code:      val.DerefStr(row.Code),
		Remark:    val.DerefStr(row.Remark),
		Items:     items,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}

func itemRowToOutput(row adjustdb.AdjustRequestItem) domain.AdjustRequestItemOutput {
	var systemQty, cbm, finalQty float64
	if row.SystemQuantity != nil {
		systemQty = row.SystemQuantity.InexactFloat64()
	}
	if row.Cbm != nil {
		cbm = row.Cbm.InexactFloat64()
	}
	if row.FinalQuantity != nil {
		finalQty = row.FinalQuantity.InexactFloat64()
	}
	return domain.AdjustRequestItemOutput{
		ID:               row.ID,
		OrgID:            row.OrgID,
		AdjustRequestID:  row.AdjustRequestID,
		Seq:              row.Seq,
		Code:             row.Code,
		Name:             val.DerefStr(row.Name),
		SKU:              val.DerefStr(row.Sku),
		PackageHU:        row.PackageHu,
		Location:         row.Location,
		SystemQuantity:   systemQty,
		CBM:              cbm,
		AdjustType:       string(row.AdjustType),
		AdjustQuantity:   row.AdjustQuantity.InexactFloat64(),
		FinalQuantity:    finalQty,
		Reason:           string(row.Reason),
		Remark:           val.DerefStr(row.Remark),
		AdjustExpiryDate: row.AdjustExpiryDate,
		InventoryID:      row.InventoryID,
	}
}
