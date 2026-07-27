package usecase

import (
	"context"
	"time"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/truck/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func (c *command) UpdateTruck(ctx context.Context, in domain.UpdateTruckInput) (*domain.TruckOutput, error) {
	if err := in.General.Validate(time.Now().UTC()); err != nil {
		return nil, err
	}
	if in.Status != "" && !in.Status.Valid() {
		return nil, errs.NewValidationError("TRUCK_INVALID_STATUS", "unknown truck status", nil)
	}

	result, err := c.repo.RetryUpdateTruck(ctx, in.ID, in.OrgID, func(t *domain.Truck) error {
		general := in.General
		// The driver snapshot is owned by the driver module, not by this RPC —
		// keep whatever is on the row rather than letting a client blank it.
		general.Driver = t.General.Driver

		t.General = general
		t.Specification = in.Specification
		t.Additional = in.Additional
		if in.Status != "" {
			t.Status = in.Status
		}
		t.Vehicle = in.Vehicle
		t.LegacyAdditional = in.LegacyAdditional
		t.Attachment = in.Attachment

		actorID := cserver.UserIDFromCtx(ctx)
		t.UpdatedByID = &actorID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(result), nil
}
