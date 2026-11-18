package usecase

import (
	"context"
	"time"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/truck/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

// truckCounterName keys the truck sequence in the shared counters table
// (legacy CounterPrefix.Truck = "TR", CounterFormat.Truck = "0000").
const truckCounterName = "TRK"

func (c *Command) CreateTruck(ctx context.Context, in domain.CreateTruckInput) (*domain.TruckOutput, error) {
	if err := in.Validate(time.Now().UTC()); err != nil {
		return nil, err
	}

	actorID := cserver.UserIDFromCtx(ctx)

	code, err := c.counter.NextCode(ctx, in.OrgID, truckCounterName)
	if err != nil {
		return nil, err
	}

	// Plate uniqueness is enforced by uq_trucks_org_plate; the repository maps
	// the unique violation to a duplicate error. The legacy read-then-write
	// check was racy and is not reproduced.
	t := domain.NewTruck(in.OrgID, in, code, actorID)
	saved, err := c.repo.InsertTruck(ctx, &t)
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(saved), nil
}

func (c *Command) UpdateTruck(ctx context.Context, in domain.UpdateTruckInput) (*domain.TruckOutput, error) {
	if err := in.Validate(time.Now().UTC()); err != nil {
		return nil, err
	}

	result, err := c.repo.RetryUpdateTruck(ctx, in.ID, in.OrgID, func(t *domain.Truck) error {
		t.Update(in)
		t.MarkUpdated(cserver.UserIDFromCtx(ctx))
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(result), nil
}

// DeleteTruck soft-deletes the truck.
//
// Legacy also refused the delete when a shipment referenced the truck
// (`transporter.truck._id`). `tms_shipments` does not exist yet — it lands in
// Wave E (06-oms-tms-merge-plan.md §11) — so that guard is deliberately
// deferred rather than faked; re-add it here as an in-transaction EXISTS check
// once the table ships.
func (c *Command) DeleteTruck(ctx context.Context, in domain.DeleteTruckInput) error {
	_, err := c.repo.RetryUpdateTruck(ctx, in.ID, in.OrgID, func(t *domain.Truck) error {
		t.SoftDelete()
		t.MarkUpdated(cserver.UserIDFromCtx(ctx))
		return nil
	})
	return err
}
