package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/point/domain"
	pgdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/point/repository/db"
)

func (q *Query) ListPoints(ctx context.Context, in domain.ListPointsInput) ([]domain.PointOutput, int32, error) {
	db := q.getDB(ctx)

	total, err := q.q.CountPoints(ctx, db, pgdb.CountPointsParams{OrgID: in.OrgID})
	if err != nil {
		return nil, 0, err
	}

	rows, err := q.q.ListPoints(ctx, db, pgdb.ListPointsParams{
		OrgID: in.OrgID,
		Lmt:   in.Limit,
		Off:   in.Offset,
	})
	if err != nil {
		return nil, 0, err
	}

	out := make([]domain.PointOutput, len(rows))
	for i, row := range rows {
		out[i] = listRowToOutput(row)
	}
	return out, int32(total), nil
}
