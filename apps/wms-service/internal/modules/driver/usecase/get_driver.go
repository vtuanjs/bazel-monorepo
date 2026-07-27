package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/driver/domain"
	driverdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/driver/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func (q *query) GetDriver(ctx context.Context, id, orgID string) (*domain.DriverOutput, error) {
	row, err := q.q.GetDriverByID(ctx, q.getDB(ctx), driverdb.GetDriverByIDParams{
		ID:    id,
		OrgID: orgID,
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("DRIVER_NOT_FOUND", "driver not found", nil)
	}
	out := rowToOutput(*row)
	return &out, nil
}
