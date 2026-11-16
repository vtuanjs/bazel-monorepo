package usecase

import (
	"context"

	"github.com/shopspring/decimal"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/report/domain"
	reportdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/report/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

// OnHand lists current stock-balance rows (`inventories`), filtered/paginated
// by the shared filter.
func (q *query) OnHand(ctx context.Context, f domain.Filter) ([]domain.OnHandOutput, int32, error) {
	db := q.getDB(ctx)

	total, err := q.q.CountOnHand(ctx, db, reportdb.CountOnHandParams{
		OrgID:        f.OrgID,
		ItemCode:     f.ItemCode,
		CustomerCode: f.CustomerCode,
		Search:       likeParam(f.Search),
		DateFrom:     f.DateFrom,
		DateTo:       f.DateTo,
	})
	if err != nil {
		return nil, 0, err
	}

	rows, err := q.q.ListOnHand(ctx, db, reportdb.ListOnHandParams{
		OrgID:        f.OrgID,
		ItemCode:     f.ItemCode,
		CustomerCode: f.CustomerCode,
		Search:       likeParam(f.Search),
		DateFrom:     f.DateFrom,
		DateTo:       f.DateTo,
		LimitVal:     f.Limit,
		OffsetVal:    f.Offset,
	})
	if err != nil {
		return nil, 0, err
	}

	out := make([]domain.OnHandOutput, len(rows))
	for i, row := range rows {
		out[i] = onHandRowToOutput(row)
	}
	return out, int32(total), nil
}

// likeParam wraps a search term for an ILIKE match, or returns nil when the
// term is empty so the -- :if guard skips the clause entirely.
func likeParam(search *string) *string {
	if search == nil || *search == "" {
		return nil
	}
	term := "%" + *search + "%"
	return &term
}

// Summary aggregates on-hand totals (quantity/volume/weight) grouped by
// item_code, filtered by the shared filter. Not paginated.
func (q *query) Summary(ctx context.Context, f domain.Filter) ([]domain.SummaryOutput, error) {
	db := q.getDB(ctx)

	rows, err := q.q.SummaryByItem(ctx, db, reportdb.SummaryByItemParams{
		OrgID:        f.OrgID,
		ItemCode:     f.ItemCode,
		CustomerCode: f.CustomerCode,
	})
	if err != nil {
		return nil, err
	}

	out := make([]domain.SummaryOutput, len(rows))
	for i, row := range rows {
		out[i] = summaryRowToOutput(row)
	}
	return out, nil
}

// StockInOut aggregates import vs export quantity per item_code within a
// date range, computed from the signed inventory_trans ledger: "in" sums the
// positive deltas, "out" sums the negative deltas.
func (q *query) StockInOut(ctx context.Context, f domain.Filter) ([]domain.StockInOutOutput, error) {
	db := q.getDB(ctx)

	rows, err := q.q.StockInOutByItem(ctx, db, reportdb.StockInOutByItemParams{
		OrgID:    f.OrgID,
		ItemCode: f.ItemCode,
		DateFrom: f.DateFrom,
		DateTo:   f.DateTo,
	})
	if err != nil {
		return nil, err
	}

	out := make([]domain.StockInOutOutput, len(rows))
	for i, row := range rows {
		out[i] = stockInOutRowToOutput(row)
	}
	return out, nil
}

// ExpiryDate lists `inventories` rows that have a non-null item_expiry_date,
// optionally narrowed by the filter's date range, ordered by
// item_expiry_date ASC.
func (q *query) ExpiryDate(ctx context.Context, f domain.Filter) ([]domain.ExpiryDateOutput, int32, error) {
	db := q.getDB(ctx)

	total, err := q.q.CountExpiryDate(ctx, db, reportdb.CountExpiryDateParams{
		OrgID:        f.OrgID,
		ItemCode:     f.ItemCode,
		CustomerCode: f.CustomerCode,
		DateFrom:     f.DateFrom,
		DateTo:       f.DateTo,
	})
	if err != nil {
		return nil, 0, err
	}

	rows, err := q.q.ListExpiryDate(ctx, db, reportdb.ListExpiryDateParams{
		OrgID:        f.OrgID,
		ItemCode:     f.ItemCode,
		CustomerCode: f.CustomerCode,
		DateFrom:     f.DateFrom,
		DateTo:       f.DateTo,
		LimitVal:     f.Limit,
		OffsetVal:    f.Offset,
	})
	if err != nil {
		return nil, 0, err
	}

	out := make([]domain.ExpiryDateOutput, len(rows))
	for i, row := range rows {
		out[i] = expiryDateRowToOutput(row)
	}
	return out, int32(total), nil
}

// Transaction lists ledger entries (`inventory_trans`), filtered by
// date-range / item_code / type, ordered by created_at DESC.
func (q *query) Transaction(ctx context.Context, f domain.Filter) ([]domain.TransactionOutput, int32, error) {
	db := q.getDB(ctx)
	transType := transTypeParam(f.Type)

	total, err := q.q.CountTransactions(ctx, db, reportdb.CountTransactionsParams{
		OrgID:    f.OrgID,
		ItemCode: f.ItemCode,
		Type:     transType,
		DateFrom: f.DateFrom,
		DateTo:   f.DateTo,
	})
	if err != nil {
		return nil, 0, err
	}

	rows, err := q.q.ListTransactions(ctx, db, reportdb.ListTransactionsParams{
		OrgID:     f.OrgID,
		ItemCode:  f.ItemCode,
		Type:      transType,
		DateFrom:  f.DateFrom,
		DateTo:    f.DateTo,
		LimitVal:  f.Limit,
		OffsetVal: f.Offset,
	})
	if err != nil {
		return nil, 0, err
	}

	out := make([]domain.TransactionOutput, len(rows))
	for i, row := range rows {
		out[i] = transactionRowToOutput(row)
	}
	return out, int32(total), nil
}

// transTypeParam converts an optional domain type string to the sqlc enum
// pointer, or nil when unset so the -- :if guard skips the clause entirely.
func transTypeParam(t *string) *reportdb.InventoryTransType {
	if t == nil || *t == "" {
		return nil
	}
	v := reportdb.InventoryTransType(*t)
	return &v
}

// ItemHistory lists every ledger movement for one specific item_code
// (required), same shape as Transaction, ordered by created_at DESC.
func (q *query) ItemHistory(ctx context.Context, f domain.Filter) ([]domain.TransactionOutput, int32, error) {
	if f.ItemCode == nil || *f.ItemCode == "" {
		return nil, 0, errs.NewValidationError("ITEM_CODE_REQUIRED", "item_code is required", nil)
	}
	db := q.getDB(ctx)

	total, err := q.q.CountItemHistory(ctx, db, reportdb.CountItemHistoryParams{
		OrgID:    f.OrgID,
		ItemCode: f.ItemCode,
		DateFrom: f.DateFrom,
		DateTo:   f.DateTo,
	})
	if err != nil {
		return nil, 0, err
	}

	rows, err := q.q.ListItemHistory(ctx, db, reportdb.ListItemHistoryParams{
		OrgID:     f.OrgID,
		ItemCode:  f.ItemCode,
		DateFrom:  f.DateFrom,
		DateTo:    f.DateTo,
		LimitVal:  f.Limit,
		OffsetVal: f.Offset,
	})
	if err != nil {
		return nil, 0, err
	}

	out := make([]domain.TransactionOutput, len(rows))
	for i, row := range rows {
		out[i] = itemHistoryRowToOutput(row)
	}
	return out, int32(total), nil
}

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
