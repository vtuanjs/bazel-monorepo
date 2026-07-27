package usecase

import (
	"context"
	"time"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/truck/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

// DeleteTruck soft-deletes the truck.
//
// Legacy also refused the delete when a shipment referenced the truck
// (`transporter.truck._id`). `tms_shipments` does not exist yet — it lands in
// Wave E (06-oms-tms-merge-plan.md §11) — so that guard is deliberately
// deferred rather than faked; re-add it here as an in-transaction EXISTS check
// once the table ships.
func (c *command) DeleteTruck(ctx context.Context, in domain.DeleteTruckInput) error {
	_, err := c.repo.RetryUpdateTruck(ctx, in.ID, in.OrgID, func(t *domain.Truck) error {
		now := time.Now()
		t.DeletedAt = &now
		actorID := cserver.UserIDFromCtx(ctx)
		t.UpdatedByID = &actorID
		return nil
	})
	return err
}
