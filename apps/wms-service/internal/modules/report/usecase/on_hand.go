package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/report/domain"
	reportdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/report/repository/db"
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
