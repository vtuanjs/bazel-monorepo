package usecase

import (
	"context"
	"time"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/driver/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

// DeleteDriver soft-deletes the record.
//
// Two legacy behaviours are intentionally absent:
//   - the "driver has already run a shipment" guard, which queried
//     shipments.transporter.driver._id. `tms_shipments` does not exist yet
//     (Wave E); the guard belongs here the moment it does.
//   - nulling out general.phone to free the number. The unique indexes are
//     partial (WHERE deleted_at IS NULL), so the soft delete releases the
//     phone, e-mail and citizen id on its own.
func (c *command) DeleteDriver(ctx context.Context, in domain.DeleteDriverInput) error {
	_, err := c.repo.RetryUpdateDriver(ctx, in.ID, in.OrgID, func(d *domain.Driver) error {
		now := time.Now().UTC()
		d.DeletedAt = &now
		actorID := cserver.UserIDFromCtx(ctx)
		d.UpdatedByID = &actorID
		return nil
	})
	return err
}
