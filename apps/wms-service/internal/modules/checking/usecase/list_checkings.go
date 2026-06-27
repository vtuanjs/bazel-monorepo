package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/checking/domain"
	checkdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/checking/repository/db"
)

func (q *Query) ListCheckings(ctx context.Context, in domain.ListCheckingsInput) ([]domain.CheckingOutput, int32, error) {
	db := q.getDB(ctx)

	total, err := q.q.CountCheckings(ctx, db, checkdb.CountCheckingsParams{OrgID: in.OrgID})
	if err != nil {
		return nil, 0, err
	}

	rows, err := q.q.ListCheckings(ctx, db, checkdb.ListCheckingsParams{
		OrgID: in.OrgID,
		Lmt:   in.Limit,
		Off:   in.Offset,
	})
	if err != nil {
		return nil, 0, err
	}

	out := make([]domain.CheckingOutput, len(rows))
	for i, row := range rows {
		out[i] = listRowToOutput(row)
	}
	return out, int32(total), nil
}
