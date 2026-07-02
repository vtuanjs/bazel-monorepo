package usecase

import (
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inventory/domain"
	invdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inventory/repository/db"
)

func deref(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func bytesVal(p *[]byte) []byte {
	if p == nil {
		return nil
	}
	return *p
}

func sumRowToBreakdown(row invdb.SumTransByLocationRow) domain.LocationBreakdownOutput {
	return domain.LocationBreakdownOutput{
		LocationID:   deref(row.LocationID),
		LocationCode: deref(row.LocationCode),
		InventoryID:  deref(row.InventoryID),
		Quantity:     row.OnHand.InexactFloat64(),
		BatchNo:      deref(row.BatchNo),
		LotNo:        deref(row.LotNo),
		ExpiryDate:   row.ItemExpiryDate,
		ReceivedDate: row.ItemReceivedDate,
	}
}

func stockRowToOutput(row invdb.ListInventoryStockRow) domain.InventoryStockOutput {
	return domain.InventoryStockOutput{
		InventoryID:   row.ID,
		ItemCode:      deref(row.ItemCode),
		ItemName:      deref(row.ItemName),
		ItemPackageHU: bytesVal(row.ItemPackageHu),
		Quantity:      row.Quantity.InexactFloat64(),
		BatchNo:       deref(row.BatchNo),
		LotNo:         deref(row.LotNo),
		ExpiryDate:    row.ItemExpiryDate,
		ReceivedDate:  row.ItemReceivedDate,
	}
}

func pickupRowToOutput(row invdb.RecommendPickupLocationsRow) domain.RecommendPickupOutput {
	return domain.RecommendPickupOutput{
		InventoryID:  deref(row.InventoryID),
		LocationID:   deref(row.LocationID),
		LocationCode: deref(row.LocationCode),
		ZoneID:       row.ZoneID,
		ZoneCode:     row.ZoneCode,
		Quantity:     row.OnHand.InexactFloat64(),
		BatchNo:      deref(row.BatchNo),
		LotNo:        deref(row.LotNo),
		ExpiryDate:   row.ItemExpiryDate,
	}
}

func zoneRowToOutput(row invdb.RecommendZoneLocationsRow) domain.RecommendZoneLocationOutput {
	return domain.RecommendZoneLocationOutput{
		LocationID:   row.LocationID,
		LocationCode: row.LocationCode,
		Available:    row.Available.InexactFloat64(),
	}
}
