package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/report/domain"
	reportdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/report/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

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
