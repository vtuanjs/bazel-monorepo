package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/point/domain"
	pgdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/point/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func (q *Query) GetPoint(ctx context.Context, id, orgID string) (*domain.PointOutput, error) {
	row, err := q.q.GetPointByID(ctx, q.getDB(ctx), pgdb.GetPointByIDParams{
		ID:    id,
		OrgID: orgID,
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("POINT_NOT_FOUND", "point not found", nil)
	}
	return rowToOutput(*row), nil
}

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

func rowToOutput(row pgdb.Point) *domain.PointOutput {
	return &domain.PointOutput{
		ID:        row.ID,
		OrgID:     row.OrgID,
		Name:      row.Name,
		Code:      row.Code,
		Latitude:  val.DerefFloat64(row.Latitude),
		Longitude: val.DerefFloat64(row.Longitude),
		Address:   val.DerefStr(row.Address),
		Remark:    val.DerefStr(row.Remark),
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}

func listRowToOutput(row pgdb.Point) domain.PointOutput {
	return domain.PointOutput{
		ID:        row.ID,
		OrgID:     row.OrgID,
		Name:      row.Name,
		Code:      row.Code,
		Latitude:  val.DerefFloat64(row.Latitude),
		Longitude: val.DerefFloat64(row.Longitude),
		Address:   val.DerefStr(row.Address),
		Remark:    val.DerefStr(row.Remark),
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}
