package usecase

import (
	"github.com/shopspring/decimal"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/domain"
	outbounddb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func headerRowToOutput(row outbounddb.OutboundOrder, items []domain.OutboundOrderItemOutput) domain.OutboundOrderOutput {
	var typ string
	if row.Type != nil {
		typ = string(*row.Type)
	}
	var priority string
	if row.Priority != nil {
		priority = string(*row.Priority)
	}
	return domain.OutboundOrderOutput{
		ID:                  row.ID,
		OrgID:               row.OrgID,
		WarehouseCode:       row.WarehouseCode,
		Code:                row.Code,
		General:             row.General,
		TotalCount:          derefBytesDB(row.TotalCount),
		TotalGrossWeight:    decInexactDB(row.TotalGrossWeight),
		TotalValue:          decInexactDB(row.TotalValue),
		TotalVolume:         decInexactDB(row.TotalVolume),
		Remark:              val.DerefStr(row.Remark),
		WMSStatus:           string(row.WmsStatus),
		RefOMS:              derefBytesDB(row.RefOms),
		Source:              string(row.Source),
		AllowCreatePicklist: val.DerefBool(row.AllowCreatePicklist),
		OutboundLocation:    derefBytesDB(row.OutboundLocation),
		Type:                typ,
		Priority:            priority,
		PriorityNumber:      decInexactDB(row.PriorityNumber),
		Note:                val.DerefStr(row.Note),
		Transportation:      derefBytesDB(row.Transportation),
		TotalCOD:            decInexactDB(row.TotalCod),
		From:                derefBytesDB(row.From),
		To:                  derefBytesDB(row.To),
		ETA:                 row.Eta,
		ETD:                 row.Etd,
		Customer:            derefBytesDB(row.Customer),
		PicklistID:          val.DerefStr(row.PicklistID),
		PicklistNo:          val.DerefStr(row.PicklistNo),
		BatchOrder:          derefBytesDB(row.BatchOrder),
		BatchOrderID:        val.DerefStr(row.BatchOrderID),
		CreatedAt:           row.CreatedAt,
		UpdatedAt:           row.UpdatedAt,
		Version:             row.Version,
		Items:               items,
	}
}

func itemRowToOutput(row outbounddb.OutboundOrderItem) domain.OutboundOrderItemOutput {
	var shelfLife int32
	if row.ShelfLife != nil {
		shelfLife = *row.ShelfLife
	}
	var method string
	if row.OutboundMethod != nil {
		method = string(*row.OutboundMethod)
	}
	return domain.OutboundOrderItemOutput{
		ID:               row.ID,
		OrgID:            row.OrgID,
		OutboundOrderID:  row.OutboundOrderID,
		Seq:              row.Seq,
		OutboundMethod:   method,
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
