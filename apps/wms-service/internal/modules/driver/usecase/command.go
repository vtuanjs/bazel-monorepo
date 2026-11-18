package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/driver/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

// CreateDriver mints the driver code and inserts the aggregate.
//
// Uniqueness of phone / e-mail / citizen id is enforced by partial unique
// indexes, not by a pre-flight read. The legacy service issued one
// findOne({$or: [phone, email]}) and then compared phone, e-mail *and* citizen
// id against that single arbitrary match, so a duplicate could slip through
// whenever two different drivers held the two matched fields. That bug is not
// reproduced.
func (c *Command) CreateDriver(ctx context.Context, in domain.CreateDriverInput) (*domain.DriverOutput, error) {
	if err := domain.ValidateEnums(in.LicenseType, in.BankName, nil); err != nil {
		return nil, err
	}
	if err := domain.ValidateIdentity(in.IDCardIssuedDate, in.LicenseExpiryDate); err != nil {
		return nil, err
	}

	actorID := cserver.UserIDFromCtx(ctx)

	code, err := c.counter.NextCode(ctx, in.OrgID, counterName)
	if err != nil {
		return nil, err
	}

	d := domain.NewDriver(in.OrgID, code, in, actorID)
	saved, err := c.repo.InsertDriver(ctx, &d)
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(saved), nil
}

// UpdateDriver replaces the editable field set inside the optimistic-lock CAS.
// The phone number is not editable — it is the driver's sign-in identity.
func (c *Command) UpdateDriver(ctx context.Context, in domain.UpdateDriverInput) (*domain.DriverOutput, error) {
	if err := domain.ValidateEnums(in.LicenseType, in.BankName, in.Status); err != nil {
		return nil, err
	}
	if err := domain.ValidateIdentity(in.IDCardIssuedDate, in.LicenseExpiryDate); err != nil {
		return nil, err
	}

	result, err := c.repo.RetryUpdateDriver(ctx, in.ID, in.OrgID, func(d *domain.Driver) error {
		d.Update(in)
		d.MarkUpdated(cserver.UserIDFromCtx(ctx))
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(result), nil
}

// MobileUpdateDriver is the driver's own self-service edit: e-mail and avatar
// only, on the record bound to the calling IAM user. The target is resolved
// from the token, never from the request, so one driver cannot edit another.
func (c *Command) MobileUpdateDriver(ctx context.Context, in domain.MobileUpdateDriverInput) (*domain.DriverOutput, error) {
	actorID := cserver.UserIDFromCtx(ctx)
	if actorID == "" {
		return nil, errs.NewUnauthorizedError("DRIVER_NO_CALLER", "no authenticated caller", nil)
	}

	current, err := c.repo.GetDriverByUserID(ctx, actorID, in.OrgID)
	if err != nil {
		return nil, err
	}

	result, err := c.repo.RetryUpdateDriver(ctx, current.ID, in.OrgID, func(d *domain.Driver) error {
		d.UpdateProfile(in)
		d.MarkUpdated(actorID)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(result), nil
}

// DeleteDriver soft-deletes the record.
//
// Two legacy behaviours are intentionally absent:
//   - the "driver has already run a shipment" guard, which queried
//     shipments.transporter.driver._id. `tms_shipments` does not exist yet
//     (Wave E); the guard belongs here the moment it does.
//   - nulling out general.phone to free the number. The unique indexes are
//     partial (WHERE deleted_at IS NULL), so the soft delete releases the
//     phone, e-mail and citizen id on its own.
func (c *Command) DeleteDriver(ctx context.Context, in domain.DeleteDriverInput) error {
	_, err := c.repo.RetryUpdateDriver(ctx, in.ID, in.OrgID, func(d *domain.Driver) error {
		d.SoftDelete()
		d.MarkUpdated(cserver.UserIDFromCtx(ctx))
		return nil
	})
	return err
}
