package usecase

import (
	"time"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/driver/domain"
	driverdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/driver/repository/db"
)

// rowToOutput maps a driver row straight to the read model. Value in, value out.
func rowToOutput(row driverdb.Driver) domain.DriverOutput {
	out := domain.DriverOutput{
		ID:    row.ID,
		OrgID: row.OrgID,
		Code:  row.Code,

		Name:              row.Name,
		Phone:             row.Phone,
		Email:             row.Email,
		IDCardNo:          row.IDCardNo,
		IDCardIssuedDate:  row.IDCardIssuedDate,
		IDCardIssuedPlace: row.IDCardIssuedPlace,
		Address:           domain.DecodeAddress(row.Address),
		Avatar:            domain.DecodeAttachment(row.Avatar),

		LicenseNo:         row.LicenseNo,
		LicenseExpiryDate: row.LicenseExpiryDate,

		Status:    string(row.Status),
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
		Version:   row.Version,
	}
	out.UserID = domain.DerefStr(row.UserID)
	out.EmergencyContactPhone = domain.DerefStr(row.EmergencyContactPhone)
	out.BankAccountNumber = domain.DerefStr(row.BankAccountNumber)
	out.BankAccountName = domain.DerefStr(row.BankAccountName)
	out.BankBranchName = domain.DerefStr(row.BankBranchName)
	if row.LicenseType != nil {
		out.LicenseType = string(*row.LicenseType)
	}
	if row.BankName != nil {
		out.BankName = string(*row.BankName)
	}
	return out
}

// dbFilter converts the domain filter into the sqlc params the dynamic query
// expects. A nil member skips its clause; an empty slice skips too, because the
// generated filter treats a nil slice as "not supplied".
type dbFilter struct {
	licenseType       *driverdb.DriverLicenseType
	licenseTypes      []driverdb.DriverLicenseType
	status            *driverdb.DriverStatus
	statuses          []driverdb.DriverStatus
	bankName          *driverdb.DriverBankName
	ignoreIDs         []string
	licenseExpiryFrom *time.Time
	licenseExpiryTo   *time.Time
	createdFrom       *time.Time
	createdTo         *time.Time
	search            *string
}

func toDBFilter(f domain.DriverFilter, search string) dbFilter {
	out := dbFilter{
		ignoreIDs:         f.IgnoreIDs,
		licenseExpiryFrom: f.LicenseExpiryFrom,
		licenseExpiryTo:   f.LicenseExpiryTo,
		createdFrom:       f.CreatedFrom,
		createdTo:         f.CreatedTo,
		search:            optionalStr(search),
	}
	if f.LicenseType != nil {
		v := driverdb.DriverLicenseType(*f.LicenseType)
		out.licenseType = &v
	}
	if f.Status != nil {
		v := driverdb.DriverStatus(*f.Status)
		out.status = &v
	}
	if f.BankName != nil {
		v := driverdb.DriverBankName(*f.BankName)
		out.bankName = &v
	}
	for _, t := range f.LicenseTypes {
		out.licenseTypes = append(out.licenseTypes, driverdb.DriverLicenseType(t))
	}
	for _, s := range f.Statuses {
		out.statuses = append(out.statuses, driverdb.DriverStatus(s))
	}
	return out
}

// optionalStr returns nil for an empty string so the dynamic filter skips the
// clause entirely rather than matching on '%%'.
func optionalStr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
