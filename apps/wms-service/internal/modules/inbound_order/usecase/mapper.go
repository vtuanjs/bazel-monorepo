package usecase

import (
	"github.com/shopspring/decimal"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inbound_order/domain"
	inbounddb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inbound_order/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func headerRowToOutput(row inbounddb.InboundOrder) domain.InboundOrderOutput {
	var qc string
	if row.QcStatus != nil {
		qc = string(*row.QcStatus)
	}
	return domain.InboundOrderOutput{
		ID:                     row.ID,
		OrgID:                  row.OrgID,
		Code:                   row.Code,
		WarehouseCode:          row.WarehouseCode,
		Warehouse:              row.Warehouse,
		Transporter:            row.Transporter,
		Transportation:         row.Transportation,
		General:                row.General,
		TotalCount:             derefBytesDB(row.TotalCount),
		TotalGrossWeight:       decInexactDB(row.TotalGrossWeight),
		TotalVolume:            decInexactDB(row.TotalVolume),
		TotalValue:             decInexactDB(row.TotalValue),
		Remark:                 val.DerefStr(row.Remark),
		WMSStatus:              string(row.WmsStatus),
		QCStatus:               qc,
		Source:                 string(row.Source),
		RefOMS:                 derefBytesDB(row.RefOms),
		AllowCreateReceiptNote: val.DerefBool(row.AllowCreateReceiptNote),
		CreatedAt:              row.CreatedAt,
		UpdatedAt:              row.UpdatedAt,
		Version:                row.Version,
	}
}

func itemRowToOutput(row inbounddb.InboundOrderItem) domain.InboundOrderItemOutput {
	var shelfLife int32
	if row.ShelfLife != nil {
		shelfLife = *row.ShelfLife
	}
	return domain.InboundOrderItemOutput{
		ID:               row.ID,
		OrgID:            row.OrgID,
		InboundOrderID:   row.InboundOrderID,
		Seq:              row.Seq,
		BatchNo:          val.DerefStr(row.BatchNo),
		Code:             val.DerefStr(row.Code),
		Name:             val.DerefStr(row.Name),
		SKU:              val.DerefStr(row.Sku),
		Barcode:          val.DerefStr(row.Barcode),
		UOM:              derefBytesDB(row.Uom),
		PackageHU:        derefBytesDB(row.PackageHu),
		ItemCount:        decInexactDB(row.ItemCount),
		UnitValue:        decInexactDB(row.UnitValue),
		TotalValue:       decInexactDB(row.TotalValue),
		GrossWeight:      decInexactDB(row.GrossWeight),
		Volume:           decInexactDB(row.Volume),
		ProductionDate:   row.ProductionDate,
		ShelfLife:        shelfLife,
		ExpiryDate:       row.ExpiryDate,
		ProductDimension: derefBytesDB(row.ProductDimension),
		ProductType:      derefBytesDB(row.ProductType),
		Measure:          derefBytesDB(row.Measure),
	}
}

func derefBytesDB(b *[]byte) []byte {
	if b == nil {
		return nil
	}
	return *b
}

func decInexactDB(d *decimal.Decimal) float64 {
	if d == nil {
		return 0
	}
	return d.InexactFloat64()
}
