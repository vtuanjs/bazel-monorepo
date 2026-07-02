package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/report/domain"
	reportdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/report/repository/db"
)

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
