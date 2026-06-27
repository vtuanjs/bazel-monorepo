package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/product/domain"
	productdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/product/repository/db"
)

func (q *query) ListProductGroups(ctx context.Context, in domain.ListProductGroupsInput) ([]domain.ProductGroupOutput, int32, error) {
	db := q.getDB(ctx)

	total, err := q.q.CountProductGroups(ctx, db, productdb.CountProductGroupsParams{OrgID: in.OrgID})
	if err != nil {
		return nil, 0, err
	}

	rows, err := q.q.ListProductGroups(ctx, db, productdb.ListProductGroupsParams{
		OrgID: in.OrgID,
		Lmt:   in.Limit,
		Off:   in.Offset,
	})
	if err != nil {
		return nil, 0, err
	}

	out := make([]domain.ProductGroupOutput, len(rows))
	for i, row := range rows {
		out[i] = pgListRowToOutput(row)
	}
	return out, int32(total), nil
}
