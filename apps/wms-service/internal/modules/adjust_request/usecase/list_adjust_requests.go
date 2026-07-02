package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/adjust_request/domain"
	adjustdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/adjust_request/repository/db"
)

func (q *query) ListAdjustRequests(ctx context.Context, in domain.ListAdjustRequestsInput) ([]domain.AdjustRequestOutput, int32, error) {
	db := q.getDB(ctx)

	total, err := q.q.CountAdjustRequests(ctx, db, adjustdb.CountAdjustRequestsParams{OrgID: in.OrgID})
	if err != nil {
		return nil, 0, err
	}

	rows, err := q.q.ListAdjustRequests(ctx, db, adjustdb.ListAdjustRequestsParams{
		OrgID: in.OrgID,
		Lmt:   in.Limit,
		Off:   in.Offset,
	})
	if err != nil {
		return nil, 0, err
	}

	out := make([]domain.AdjustRequestOutput, len(rows))
	for i, row := range rows {
		itemRows, err := q.q.ListAdjustRequestItemsByParent(ctx, db, adjustdb.ListAdjustRequestItemsByParentParams{
			OrgID:           in.OrgID,
			AdjustRequestID: row.ID,
		})
		if err != nil {
			return nil, 0, err
		}
		out[i] = *headerRowToOutput(row, itemRows)
	}
	return out, int32(total), nil
}
