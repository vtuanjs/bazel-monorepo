package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/driver/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

// CreateDriver mints the driver code and inserts the aggregate.
//
// Uniqueness of phone / e-mail / citizen id is enforced by partial unique
// indexes, not by a pre-flight read. The legacy service issued one
// findOne({$or: [phone, email]}) and then compared phone, e-mail *and* citizen
// id against that single arbitrary match, so a duplicate could slip through
// whenever two different drivers held the two matched fields. That bug is not
// reproduced.
func (c *command) CreateDriver(ctx context.Context, in domain.CreateDriverInput) (*domain.DriverOutput, error) {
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
