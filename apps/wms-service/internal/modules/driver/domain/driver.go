package domain

import (
	"encoding/json"
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
)

// Status mirrors the DB enum driver_status (legacy EDriverStatus).
type Status string

const (
	StatusActivated  Status = "ACTIVATED"
	StatusDeactivate Status = "DEACTIVATE"
)

// Valid reports whether s is a known driver status.
func (s Status) Valid() bool {
	switch s {
	case StatusActivated, StatusDeactivate:
		return true
	}
	return false
}

// LicenseType mirrors the DB enum driver_license_type (legacy
// EDriverLicenseType — Vietnamese driving licence classes).
type LicenseType string

const (
	LicenseTypeB1  LicenseType = "B1"
	LicenseTypeB2  LicenseType = "B2"
	LicenseTypeC   LicenseType = "C"
	LicenseTypeD   LicenseType = "D"
	LicenseTypeE   LicenseType = "E"
	LicenseTypeF   LicenseType = "F"
	LicenseTypeFB2 LicenseType = "FB2"
	LicenseTypeFC  LicenseType = "FC"
	LicenseTypeFE  LicenseType = "FE"
)

// Valid reports whether t is a known licence class.
func (t LicenseType) Valid() bool {
	switch t {
	case LicenseTypeB1, LicenseTypeB2, LicenseTypeC, LicenseTypeD, LicenseTypeE,
		LicenseTypeF, LicenseTypeFB2, LicenseTypeFC, LicenseTypeFE:
		return true
	}
	return false
}

// BankName mirrors the DB enum driver_bank_name (legacy EBankName). The set is
// the Vietnamese bank list the legacy TMS shipped; values are verbatim.
type BankName string

// bankNames is the authoritative value set, kept in one place so Valid stays a
// map lookup rather than a 49-arm switch.
var bankNames = map[BankName]struct{}{
	"ABBANK": {}, "ACB": {}, "AGRIBANK": {}, "ANZVL": {}, "BAC_A_BANK": {},
	"BAOVIET_BANK": {}, "BIDV": {}, "CB": {}, "CIMB": {}, "CO_OP_BANK": {},
	"DONG_A_BANK": {}, "EXIMBANK": {}, "GP_BANK": {}, "HD_BANK": {}, "HLBVN": {},
	"HSBC": {}, "IVB": {}, "KIENLONGBANK": {}, "LIEN_VIET_POST_BANK": {},
	"MBBANK": {}, "MSB": {}, "NAM_A_BANK": {}, "NCB": {}, "OCB": {},
	"OCEAN_BANK": {}, "P_VCOM_BANK": {}, "PBVN": {}, "PG_BANK": {},
	"SACOMBANK": {}, "SAIGONBANK": {}, "SCB": {}, "SCBVL": {}, "SE_A_BANK": {},
	"SHB": {}, "SHBVN": {}, "TECHCOMBANK": {}, "TP_BANK": {}, "UOB": {},
	"VBSP": {}, "VDB": {}, "VIB": {}, "VIET_A_BANK": {}, "VIET_CAPITAL_BANK": {},
	"VIETBANK": {}, "VIETCOMBANK": {}, "VIETIN_BANK": {}, "VP_BANK": {},
	"VRB": {}, "WOORI": {},
}

// Valid reports whether b is a known bank.
func (b BankName) Valid() bool {
	_, ok := bankNames[b]
	return ok
}

// Address is the legacy BaseAddress sub-document, stored as one JSONB column.
type Address struct {
	Name       string `json:"name,omitempty"`
	Path       string `json:"path,omitempty"`
	Street     string `json:"street,omitempty"`
	Province   string `json:"province,omitempty"`
	ProvinceID string `json:"provinceId,omitempty"`
	District   string `json:"district,omitempty"`
	DistrictID string `json:"districtId,omitempty"`
	Ward       string `json:"ward,omitempty"`
	WardID     string `json:"wardId,omitempty"`
	Landmark   string `json:"landmark,omitempty"`
	Country    string `json:"country,omitempty"`
	Latitude   string `json:"latitude,omitempty"`
	Longitude  string `json:"longitude,omitempty"`
	Link       string `json:"link,omitempty"`
}

// Attachment is the legacy Attachment sub-document (the driver's avatar),
// stored as one JSONB column.
type Attachment struct {
	URL  string `json:"url,omitempty"`
	Name string `json:"name,omitempty"`
	Type string `json:"type,omitempty"`
	Size int64  `json:"size,omitempty"`
}

// Driver is the TMS driver aggregate. Every identity field on it is personal
// data; nothing in this module logs it.
type Driver struct {
	ID     string
	OrgID  string
	Code   string
	UserID *string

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
	LicenseType       *LicenseType

	EmergencyContactPhone *string

	BankName          *BankName
	BankAccountNumber *string
	BankAccountName   *string
	BankBranchName    *string

	Status Status

	CreatedAt   time.Time
	UpdatedAt   time.Time
	CreatedByID *string
	UpdatedByID *string
	DeletedAt   *time.Time
	Version     int32
}

// NewDriver builds a fresh Driver aggregate. Version is DB-managed (DEFAULT 1
// on insert) and read back from the row.
func NewDriver(orgID, code string, in CreateDriverInput, actorID string) Driver {
	now := time.Now().UTC()
	return Driver{
		ID:     idutil.Uuidv7(),
		OrgID:  orgID,
		Code:   code,
		UserID: in.UserID,

		Name:              in.Name,
		Phone:             in.Phone,
		Email:             in.Email,
		IDCardNo:          in.IDCardNo,
		IDCardIssuedDate:  in.IDCardIssuedDate,
		IDCardIssuedPlace: in.IDCardIssuedPlace,
		Address:           in.Address,

		LicenseNo:         in.LicenseNo,
		LicenseExpiryDate: in.LicenseExpiryDate,
		LicenseType:       in.LicenseType,

		EmergencyContactPhone: in.EmergencyContactPhone,

		BankName:          in.BankName,
		BankAccountNumber: in.BankAccountNumber,
		BankAccountName:   in.BankAccountName,
		BankBranchName:    in.BankBranchName,

		// Legacy created every driver enabled; the status enum only ever moved
		// via an explicit update.
		Status:      StatusActivated,
		CreatedAt:   now,
		UpdatedAt:   now,
		CreatedByID: &actorID,
		UpdatedByID: &actorID,
	}
}

// Update replaces the editable field set. The phone number is not editable —
// it is the driver's sign-in identity. Status is optional: an update that omits
// it leaves the driver's activation state alone.
func (d *Driver) Update(in UpdateDriverInput) {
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

	if in.Status != nil {
		d.Status = *in.Status
	}
}

// UpdateProfile is the driver's own self-service edit: e-mail and avatar only.
// An empty e-mail or nil avatar means "leave it alone" — the legacy mobile
// payload stripped undefined keys before merging, so omitting a field never
// cleared it.
func (d *Driver) UpdateProfile(in MobileUpdateDriverInput) {
	if in.Email != "" {
		d.Email = in.Email
	}
	if in.Avatar != nil {
		d.Avatar = in.Avatar
	}
}

// SoftDelete marks the driver deleted and records who did it.
func (d *Driver) SoftDelete() {
	now := time.Now().UTC()
	d.DeletedAt = &now
}

// ValidateIdentity enforces the two legacy create-time invariants: a citizen ID
// cannot have been issued in the future, and a driving licence must not already
// have expired. Both dates are compared against now.
//
// Legacy applied these on update too, but unconditionally — an update payload
// that omitted idCard or license compared `undefined <= now` and always threw,
// so a partial update was impossible. Here the caller passes only the dates it
// actually has (zero time = "not supplied") and the checks skip.
func ValidateIdentity(idCardIssuedDate, licenseExpiryDate time.Time) error {
	now := time.Now().UTC()
	if !idCardIssuedDate.IsZero() && idCardIssuedDate.After(now) {
		return errs.NewValidationError(
			"DRIVER_ID_CARD_ISSUED_DATE_IN_FUTURE",
			"citizen id issued date must not be in the future",
			nil,
		)
	}
	if !licenseExpiryDate.IsZero() && licenseExpiryDate.Before(now) {
		return errs.NewValidationError(
			"DRIVER_LICENSE_EXPIRED",
			"driving licence expiry date must be in the future",
			nil,
		)
	}
	return nil
}

// ValidateEnums rejects unknown enum values before they reach Postgres, so the
// caller gets a validation error instead of a driver-level type error.
func ValidateEnums(licenseType *LicenseType, bankName *BankName, status *Status) error {
	if licenseType != nil && !licenseType.Valid() {
		return errs.NewValidationError("DRIVER_INVALID_LICENSE_TYPE", "unknown driving licence class", nil)
	}
	if bankName != nil && !bankName.Valid() {
		return errs.NewValidationError("DRIVER_INVALID_BANK_NAME", "unknown bank", nil)
	}
	if status != nil && !status.Valid() {
		return errs.NewValidationError("DRIVER_INVALID_STATUS", "unknown driver status", nil)
	}
	return nil
}

// EncodeAddress marshals the address sub-document for its JSONB column.
func EncodeAddress(a *Address) *[]byte { return encodeJSON(a) }

// DecodeAddress unmarshals the address JSONB column. Malformed JSON yields nil
// rather than an error: the column is a denormalised snapshot, and a bad row
// must not make the whole driver unreadable.
func DecodeAddress(raw *[]byte) *Address {
	var a Address
	if !decodeJSON(raw, &a) {
		return nil
	}
	return &a
}

// EncodeAttachment marshals the avatar sub-document for its JSONB column.
func EncodeAttachment(a *Attachment) *[]byte { return encodeJSON(a) }

// DecodeAttachment unmarshals the avatar JSONB column.
func DecodeAttachment(raw *[]byte) *Attachment {
	var a Attachment
	if !decodeJSON(raw, &a) {
		return nil
	}
	return &a
}

func encodeJSON(v any) *[]byte {
	if v == nil || isNilPtr(v) {
		return nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	return &b
}

func decodeJSON(raw *[]byte, dst any) bool {
	if raw == nil || len(*raw) == 0 {
		return false
	}
	return json.Unmarshal(*raw, dst) == nil
}

// isNilPtr reports whether v is a typed nil pointer, which json.Marshal would
// otherwise encode as the literal "null".
func isNilPtr(v any) bool {
	switch p := v.(type) {
	case *Address:
		return p == nil
	case *Attachment:
		return p == nil
	}
	return false
}

// MarkUpdated stamps the audit fields for a mutation made by actorID. Call it
// alongside every state-change method; version is bumped by the repository.
func (d *Driver) MarkUpdated(actorID string) {
	d.UpdatedAt = time.Now().UTC()
	d.UpdatedByID = &actorID
}
