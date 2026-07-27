package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/driver/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

// UpdateDriver replaces the editable field set inside the optimistic-lock CAS.
// The phone number is not editable — it is the driver's sign-in identity.
func (c *command) UpdateDriver(ctx context.Context, in domain.UpdateDriverInput) (*domain.DriverOutput, error) {
	if err := domain.ValidateEnums(in.LicenseType, in.BankName, in.Status); err != nil {
		return nil, err
	}
	if err := domain.ValidateIdentity(in.IDCardIssuedDate, in.LicenseExpiryDate); err != nil {
		return nil, err
	}

	result, err := c.repo.RetryUpdateDriver(ctx, in.ID, in.OrgID, func(d *domain.Driver) error {
		d.Name = in.Name
		d.Email = in.Email
		d.IDCardNo = in.IDCardNo
		d.IDCardIssuedDate = in.IDCardIssuedDate
		d.IDCardIssuedPlace = in.IDCardIssuedPlace
		d.Address = in.Address

		d.LicenseNo = in.LicenseNo
		d.LicenseExpiryDate = in.LicenseExpiryDate
		d.LicenseType = in.LicenseType

		d.EmergencyContactPhone = in.EmergencyContactPhone

		d.BankName = in.BankName
		d.BankAccountNumber = in.BankAccountNumber
		d.BankAccountName = in.BankAccountName
		d.BankBranchName = in.BankBranchName

		// Status is optional: an update that omits it leaves the driver's
		// activation state alone.
		if in.Status != nil {
			d.Status = *in.Status
		}

		actorID := cserver.UserIDFromCtx(ctx)
		d.UpdatedByID = &actorID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(result), nil
}
