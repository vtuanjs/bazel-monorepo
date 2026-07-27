package usecase

import (
	"context"
	"time"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/truck/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

// truckCounterName keys the truck sequence in the shared counters table
// (legacy CounterPrefix.Truck = "TR", CounterFormat.Truck = "0000").
const truckCounterName = "TRK"

func (c *command) CreateTruck(ctx context.Context, in domain.CreateTruckInput) (*domain.TruckOutput, error) {
	if err := in.General.Validate(time.Now().UTC()); err != nil {
		return nil, err
	}
	if in.Status != "" && !in.Status.Valid() {
		return nil, errs.NewValidationError("TRUCK_INVALID_STATUS", "unknown truck status", nil)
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
