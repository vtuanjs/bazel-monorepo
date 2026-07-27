package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/driver/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

// MobileUpdateDriver is the driver's own self-service edit: e-mail and avatar
// only, on the record bound to the calling IAM user. The target is resolved
// from the token, never from the request, so one driver cannot edit another.
func (c *command) MobileUpdateDriver(ctx context.Context, in domain.MobileUpdateDriverInput) (*domain.DriverOutput, error) {
	actorID := cserver.UserIDFromCtx(ctx)
	if actorID == "" {
		return nil, errs.NewUnauthorizedError("DRIVER_NO_CALLER", "no authenticated caller", nil)
	}

	current, err := c.repo.GetDriverByUserID(ctx, actorID, in.OrgID)
	if err != nil {
		return nil, err
	}

	result, err := c.repo.RetryUpdateDriver(ctx, current.ID, in.OrgID, func(d *domain.Driver) error {
		// An empty e-mail means "leave it alone": the legacy mobile payload
		// stripped undefined keys before merging, so omitting a field never
		// cleared it.
		if in.Email != "" {
			d.Email = in.Email
		}
		if in.Avatar != nil {
			d.Avatar = in.Avatar
		}
		d.UpdatedByID = &actorID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(result), nil
}
