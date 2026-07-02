package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/report/domain"
	reportdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/report/repository/db"
)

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
