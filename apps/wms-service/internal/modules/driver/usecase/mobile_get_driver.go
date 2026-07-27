package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/driver/domain"
	driverdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/driver/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

// MobileGetDriver returns the record bound to the calling IAM user. It takes no
// id: the mobile surface may only ever read the caller's own personal data.
func (q *query) MobileGetDriver(ctx context.Context, orgID string) (*domain.DriverOutput, error) {
	userID := cserver.UserIDFromCtx(ctx)
	if userID == "" {
		return nil, errs.NewUnauthorizedError("DRIVER_NO_CALLER", "no authenticated caller", nil)
	}

	row, err := q.q.GetDriverByUserID(ctx, q.getDB(ctx), driverdb.GetDriverByUserIDParams{
		UserID: &userID,
		OrgID:  orgID,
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
