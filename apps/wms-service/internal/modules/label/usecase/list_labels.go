package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/label/domain"
	labeldb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/label/repository/db"
)

func (q *query) ListLabels(ctx context.Context, in domain.ListLabelsInput) ([]domain.LabelOutput, int32, error) {
	db := q.getDB(ctx)

	total, err := q.q.CountLabels(ctx, db, labeldb.CountLabelsParams{OrgID: in.OrgID})
	if err != nil {
		return nil, 0, err
	}

	rows, err := q.q.ListLabels(ctx, db, labeldb.ListLabelsParams{
		OrgID: in.OrgID,
		Lmt:   in.Limit,
		Off:   in.Offset,
	})
	if err != nil {
		return nil, 0, err
	}

	out := make([]domain.LabelOutput, len(rows))
	for i, row := range rows {
		out[i] = listRowToOutput(row)
	}
	return out, int32(total), nil
}
