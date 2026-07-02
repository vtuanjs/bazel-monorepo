package usecase

import (
	"github.com/shopspring/decimal"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/report/domain"
	reportdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/report/repository/db"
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

func decVal(d *decimal.Decimal) float64 {
	if d == nil {
		return 0
	}
	return d.InexactFloat64()
}

func onHandRowToOutput(row reportdb.ListOnHandRow) domain.OnHandOutput {
	return domain.OnHandOutput{
		ID:               row.ID,
		ItemCode:         deref(row.ItemCode),
		ItemName:         deref(row.ItemName),
		ItemPackageHU:    bytesVal(row.ItemPackageHu),
		BatchNo:          deref(row.BatchNo),
		LotNo:            deref(row.LotNo),
		CustomerID:       deref(row.CustomerID),
		CustomerCode:     deref(row.CustomerCode),
		Quantity:         row.Quantity.InexactFloat64(),
		Volume:           decVal(row.Volume),
		Weight:           decVal(row.Weight),
		ItemExpiryDate:   row.ItemExpiryDate,
		ItemReceivedDate: row.ItemReceivedDate,
		RefID:            deref(row.RefID),
		RefCode:          deref(row.RefCode),
	}
}

func summaryRowToOutput(row reportdb.SummaryByItemRow) domain.SummaryOutput {
	return domain.SummaryOutput{
		ItemCode:      deref(row.ItemCode),
		TotalQuantity: row.TotalQuantity.InexactFloat64(),
		TotalVolume:   row.TotalVolume.InexactFloat64(),
		TotalWeight:   row.TotalWeight.InexactFloat64(),
	}
}

func transactionRowToOutput(row reportdb.ListTransactionsRow) domain.TransactionOutput {
	return domain.TransactionOutput{
		ID:            row.ID,
		ItemCode:      deref(row.ItemCode),
		Type:          string(row.Type),
		Quantity:      row.Quantity.InexactFloat64(),
		LocationCode:  deref(row.LocationCode),
		RefCode:       deref(row.RefCode),
		TransactionID: row.TransactionID,
		CreatedAt:     row.CreatedAt,
	}
}

func itemHistoryRowToOutput(row reportdb.ListItemHistoryRow) domain.TransactionOutput {
	return domain.TransactionOutput{
		ID:            row.ID,
		ItemCode:      deref(row.ItemCode),
		Type:          string(row.Type),
		Quantity:      row.Quantity.InexactFloat64(),
		LocationCode:  deref(row.LocationCode),
		RefCode:       deref(row.RefCode),
		TransactionID: row.TransactionID,
		CreatedAt:     row.CreatedAt,
	}
}

func expiryDateRowToOutput(row reportdb.ListExpiryDateRow) domain.ExpiryDateOutput {
	return domain.ExpiryDateOutput{
		ID:               row.ID,
		ItemCode:         deref(row.ItemCode),
		ItemName:         deref(row.ItemName),
		BatchNo:          deref(row.BatchNo),
		LotNo:            deref(row.LotNo),
		Quantity:         row.Quantity.InexactFloat64(),
		ItemExpiryDate:   row.ItemExpiryDate,
		ItemReceivedDate: row.ItemReceivedDate,
	}
}

func stockInOutRowToOutput(row reportdb.StockInOutByItemRow) domain.StockInOutOutput {
	return domain.StockInOutOutput{
		ItemCode: deref(row.ItemCode),
		TotalIn:  row.TotalIn.InexactFloat64(),
		TotalOut: row.TotalOut.InexactFloat64(),
	}
}
