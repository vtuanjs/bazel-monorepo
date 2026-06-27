package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/point/domain"
	pgdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/point/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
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
