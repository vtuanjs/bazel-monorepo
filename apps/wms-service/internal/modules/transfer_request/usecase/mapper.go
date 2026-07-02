package usecase

import (
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/transfer_request/domain"
	transferdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/transfer_request/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func headerRowToOutput(row transferdb.TransferRequest, itemRows []transferdb.TransferRequestItem) *domain.TransferRequestOutput {
	items := make([]domain.TransferRequestItemOutput, len(itemRows))
	for i, ir := range itemRows {
		items[i] = itemRowToOutput(ir)
	}
	return &domain.TransferRequestOutput{
		ID:        row.ID,
		OrgID:     row.OrgID,
		Code:      val.DerefStr(row.Code),
		Remark:    val.DerefStr(row.Remark),
		Items:     items,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}

func derefBytes(b *[]byte) []byte {
	if b == nil {
		return nil
	}
	return *b
}

func itemRowToOutput(row transferdb.TransferRequestItem) domain.TransferRequestItemOutput {
	var qty float64
	if row.Quantity != nil {
		qty = row.Quantity.InexactFloat64()
	}
	var data string
	if row.Data != nil {
		data = string(*row.Data)
	}
	return domain.TransferRequestItemOutput{
		ID:                row.ID,
		OrgID:             row.OrgID,
		TransferRequestID: row.TransferRequestID,
		Seq:               row.Seq,
		ItemCode:          val.DerefStr(row.ItemCode),
		Name:              val.DerefStr(row.Name),
		SKU:               val.DerefStr(row.Sku),
		UOM:               derefBytes(row.Uom),
		PackageHU:         derefBytes(row.PackageHu),
		Quantity:          qty,
		FromLocation:      derefBytes(row.FromLocation),
		ToLocation:        derefBytes(row.ToLocation),
		InventoryID:       val.DerefStr(row.InventoryID),
		Data:              data,
	}
}
