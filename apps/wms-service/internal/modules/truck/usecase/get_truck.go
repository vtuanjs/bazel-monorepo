package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/truck/domain"
	truckdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/truck/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func (q *query) GetTruck(ctx context.Context, id, orgID string) (*domain.TruckOutput, error) {
	row, err := q.q.GetTruckByID(ctx, q.getDB(ctx), truckdb.GetTruckByIDParams{ID: id, OrgID: orgID})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("TRUCK_NOT_FOUND", "truck not found", nil)
	}
	out := rowToOutput(*row)
	return &out, nil
}
