package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/report/domain"
	reportdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/report/repository/db"
)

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
