package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/report/domain"
	reportdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/report/repository/db"
)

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
