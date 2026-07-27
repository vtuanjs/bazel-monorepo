package domain

import "time"

// CreateDriverInput is the create payload. It carries no actor id — the usecase
// reads that from the auth context.
type CreateDriverInput struct {
	OrgID  string
	UserID *string

	Name              string
	Phone             string
	Email             string
	IDCardNo          string
	IDCardIssuedDate  time.Time
	IDCardIssuedPlace string
	Address           *Address

	LicenseNo         string
	LicenseExpiryDate time.Time
	LicenseType       *LicenseType

	EmergencyContactPhone *string

	BankName          *BankName
	BankAccountNumber *string
	BankAccountName   *string
	BankBranchName    *string
}

// UpdateDriverInput replaces the editable field set. Phone is absent on
// purpose: it is the driver's sign-in identity and the legacy update DTO
// skipped it too.
type UpdateDriverInput struct {
	ID    string
	OrgID string

	Name              string
	Email             string
	IDCardNo          string
	IDCardIssuedDate  time.Time
	IDCardIssuedPlace string
	Address           *Address

	LicenseNo         string
	LicenseExpiryDate time.Time
	LicenseType       *LicenseType

	EmergencyContactPhone *string

	BankName          *BankName
	BankAccountNumber *string
	BankAccountName   *string
	BankBranchName    *string

	Status  *Status
	Version int32
}

// MobileUpdateDriverInput is the driver's own self-service payload: e-mail and
// avatar only, on the record bound to the calling user.
type MobileUpdateDriverInput struct {
	OrgID  string
	Email  string
	Avatar *Attachment
}

type DeleteDriverInput struct {
	ID      string
	OrgID   string
	Version int32
}

// ListDriversInput carries the search term, the filter set and paging.
type ListDriversInput struct {
	OrgID  string
	Search string
	Filter DriverFilter
	Limit  int32
	Offset int32
}

// ExportDriversInput is ListDriversInput without paging.
type ExportDriversInput struct {
	OrgID  string
	Search string
	Filter DriverFilter
}

// DriverFilter mirrors the legacy DriverFilter, minus the filters that targeted
// the deprecated `additional` sub-document (contract type, position, start of
// work) — the Mongo schema never persisted it, so those filters matched nothing.
type DriverFilter struct {
	LicenseType       *LicenseType
	LicenseTypes      []LicenseType
	LicenseExpiryFrom *time.Time
	LicenseExpiryTo   *time.Time
	CreatedFrom       *time.Time
	CreatedTo         *time.Time
	Status            *Status
	Statuses          []Status
	IgnoreIDs         []string
	BankName          *BankName
}

// DriverOutput is the read model returned to transport.
type DriverOutput struct {
	ID     string
	OrgID  string
	Code   string
	UserID string

	Name              string
	Phone             string
	Email             string
	IDCardNo          string
	IDCardIssuedDate  time.Time
	IDCardIssuedPlace string
	Address           *Address
	Avatar            *Attachment

	LicenseNo         string
	LicenseExpiryDate time.Time
	LicenseType       string

	EmergencyContactPhone string

	BankName          string
	BankAccountNumber string
	BankAccountName   string
	BankBranchName    string

	Status    string
	CreatedAt time.Time
	UpdatedAt time.Time
	Version   int32
}

// ToOutput maps the aggregate to its read model. Returns nil for a nil input so
// callers must still guard their error before calling it.
func ToOutput(d *Driver) *DriverOutput {
	if d == nil {
		return nil
	}
	out := DriverOutput{
		ID:    d.ID,
		OrgID: d.OrgID,
		Code:  d.Code,

		Name:              d.Name,
		Phone:             d.Phone,
		Email:             d.Email,
		IDCardNo:          d.IDCardNo,
		IDCardIssuedDate:  d.IDCardIssuedDate,
		IDCardIssuedPlace: d.IDCardIssuedPlace,
		Address:           d.Address,
		Avatar:            d.Avatar,

		LicenseNo:         d.LicenseNo,
		LicenseExpiryDate: d.LicenseExpiryDate,

		Status:    string(d.Status),
		CreatedAt: d.CreatedAt,
		UpdatedAt: d.UpdatedAt,
		Version:   d.Version,
	}
	out.UserID = DerefStr(d.UserID)
	out.EmergencyContactPhone = DerefStr(d.EmergencyContactPhone)
	out.BankAccountNumber = DerefStr(d.BankAccountNumber)
	out.BankAccountName = DerefStr(d.BankAccountName)
	out.BankBranchName = DerefStr(d.BankBranchName)
	if d.LicenseType != nil {
		out.LicenseType = string(*d.LicenseType)
	}
	if d.BankName != nil {
		out.BankName = string(*d.BankName)
	}
	return &out
}

// DerefStr returns the pointed-to string, or "" when the pointer is nil.
func DerefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
