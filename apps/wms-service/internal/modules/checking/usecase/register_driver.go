package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/checking/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

// RegisterDriver creates a new checking record from a public (unauthenticated) driver self-registration.
// orgID comes from the request body since there is no auth context.
func (c *Command) RegisterDriver(ctx context.Context, in domain.RegisterDriverInput) (*domain.CheckingOutput, error) {
	code, err := c.counter.NextCode(ctx, in.OrgID, "CHK")
	if err != nil {
		return nil, err
	}

	ch := domain.NewChecking(in.OrgID, code)
	ch.VehiclePlate = val.PtrStr(in.VehiclePlate)
	ch.DriverName = val.PtrStr(in.DriverName)
	ch.DriverPhone = val.PtrStr(in.DriverPhone)
	ch.DriverIDNo = val.PtrStr(in.DriverIDNo)
	ch.ScheduledAt = in.ScheduledAt

	saved, err := c.repo.InsertChecking(ctx, &ch)
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(saved), nil
}
