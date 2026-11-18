package domain

import (
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
)

// Type is a truck_type enum value. Values keep their legacy spelling
// (base-models/transport.ts → ETruckType) so migrated data and existing API
// clients stay compatible.
type Type string

const (
	TypeRefrigerated Type = "REFRIGERATED_TRUCKS"
	TypeDryBox       Type = "DRY_BOX_TRUCKS"
	TypeCanvasBody   Type = "CANVAS_BODY_TRUCKS"
	TypeMezzanine    Type = "MEZZANINE_TRUCKS"
	TypeLorryCrane   Type = "LORRY_CRANE_TRUCKS"
	TypeCylinderLift Type = "CYLINDER_LIFT_TRUCKS"
	TypeDump         Type = "DUMP_TRUCKS"
	TypeTank         Type = "TANK_TRUCKS"
	TypeTractor      Type = "TRACTOR_TRUCKS"
	TypeVan          Type = "VAN_TRUCKS"
	TypeOtherTrucks  Type = "OTHER_TRUCKS"
)

// Valid reports whether t is a known truck type.
func (t Type) Valid() bool {
	switch t {
	case TypeRefrigerated, TypeDryBox, TypeCanvasBody, TypeMezzanine, TypeLorryCrane,
		TypeCylinderLift, TypeDump, TypeTank, TypeTractor, TypeVan, TypeOtherTrucks:
		return true
	}
	return false
}

// TrailerType is a trailer_type enum value (legacy ETrailerType).
type TrailerType string

const (
	TrailerSideKit     TrailerType = "SIDE_KIT_TRAILERS"
	TrailerFlatbed     TrailerType = "FLATBED_TRAILERS"
	TrailerLowSideKit  TrailerType = "LOW_SIDE_KIT_TRAILERS"
	TrailerLowBoy      TrailerType = "LOW_BOY_TRAILERS"
	TrailerTanker      TrailerType = "TANKER_TRAILERS"
	TrailerContainer20 TrailerType = "CONTAINER_20_FT_TRAILERS"
	TrailerContainer40 TrailerType = "CONTAINER_40_FT_TRAILERS"
	TrailerDump        TrailerType = "DUMP_TRAILERS"
	TrailerOther       TrailerType = "OTHER_TRAILERS"
)

// Valid reports whether t is a known trailer type.
func (t TrailerType) Valid() bool {
	switch t {
	case TrailerSideKit, TrailerFlatbed, TrailerLowSideKit, TrailerLowBoy, TrailerTanker,
		TrailerContainer20, TrailerContainer40, TrailerDump, TrailerOther:
		return true
	}
	return false
}

// Status is a truck_status enum value (legacy ETruckStatus).
type Status string

const (
	StatusActivated  Status = "ACTIVATED"
	StatusDeactivate Status = "DEACTIVATE"
)

// Valid reports whether s is a known truck status.
func (s Status) Valid() bool {
	return s == StatusActivated || s == StatusDeactivate
}

// GPSProvider is a truck_gps_provider enum value (legacy ETruckGPSProvider).
//
// The legacy enum spells VIETMAP as "  VIETMAP" (two leading spaces — a typo in
// tms-models/truck/enum.ts). That padding is not reproduced: it would break
// every equality check a client makes against the value.
type GPSProvider string

const (
	GPSVietmap    GPSProvider = "VIETMAP"
	GPSVEcom      GPSProvider = "V_ECOM"
	GPSViettel    GPSProvider = "VIETTEL"
	GPSAdsun      GPSProvider = "ADSUN"
	GPSEposi      GPSProvider = "EPOSI"
	GPSVietcom    GPSProvider = "VIETCOM"
	GPSVietTech   GPSProvider = "VIET_TECH"
	GPSVnet       GPSProvider = "VNET"
	GPSBinhAn     GPSProvider = "BINH_AN"
	GPSBinhMinh   GPSProvider = "BINH_MINH"
	GPSVietGlobal GPSProvider = "VIET_GLOBAL"
	GPSProtrack   GPSProvider = "PROTRACK"
	GPSEup        GPSProvider = "EUP"
	GPSVns        GPSProvider = "VNS"
	GPSKhanhHoi   GPSProvider = "GPS_KHANH_HOI"
	GPSITracking  GPSProvider = "GPS_ITRACKING"
	GPSLika       GPSProvider = "LIKA_GPS"
	GPSVnetGPS    GPSProvider = "VNETGPS"
)

// Valid reports whether p is a known GPS provider.
func (p GPSProvider) Valid() bool {
	switch p {
	case GPSVietmap, GPSVEcom, GPSViettel, GPSAdsun, GPSEposi, GPSVietcom, GPSVietTech,
		GPSVnet, GPSBinhAn, GPSBinhMinh, GPSVietGlobal, GPSProtrack, GPSEup, GPSVns,
		GPSKhanhHoi, GPSITracking, GPSLika, GPSVnetGPS:
		return true
	}
	return false
}

// General is the legacy `general` sub-document: identity and registration.
type General struct {
	TruckPlate              string
	TruckType               Type
	TrailerType             *TrailerType
	Brand                   *string
	TruckModel              *string
	ManufactureDate         *time.Time
	Color                   *string
	EngineNumber            *string
	ChassisNumber           *string
	GPSProvider             *GPSProvider
	RegistrationCapacity    *float64
	RegistrationNumber      *string
	RegistrationExpiryDate  *time.Time
	SubsidizedEffectiveDate *time.Time
	// Driver is a RefDriver snapshot maintained by the driver module (legacy:
	// the truck pipeline's syncFromDriver task). The truck commands never
	// overwrite it — see UpdateTruck.
	Driver *[]byte
}

// Specification is the legacy `specification` sub-document: load capacities.
type Specification struct {
	CapacityByTon *float64
	CapacityByCBM *float64
	CargoLength   *float64 // cm
	SupportFuel   *float64 // liter
}

// Additional holds the four insurance/ownership fields the legacy list and
// export endpoints filter and search on.
type Additional struct {
	OperationParty          *string
	PhysicalInsuranceNo     *string
	PhysicalInsuranceExpiry *time.Time
	BankExpiry              *time.Time
}

// Truck is a fleet vehicle. TMS-only master data; it keeps its bare name
// because no OMS/WMS entity collides with it.
type Truck struct {
	ID            string
	OrgID         string
	Code          string
	General       General
	Specification Specification
	Additional    Additional
	Status        Status

	// Deprecated legacy embeds kept verbatim for a lossless Mongo→Postgres ETL.
	// LegacyAdditional maps to the `additional` JSONB column (the parts of the
	// legacy TruckAdditional that are not promoted to Additional above).
	Vehicle          *[]byte
	LegacyAdditional *[]byte
	Attachment       *[]byte

	CreatedAt   time.Time
	UpdatedAt   time.Time
	CreatedByID *string
	UpdatedByID *string
	DeletedAt   *time.Time
	Version     int32
}

// Validate enforces the invariants the legacy TruckService applied on create
// and update.
//
// Deviation from legacy: the three date rules there were written as
// `!(value && value <= now)`, so a *missing* optional date failed validation —
// every update had to resend subsidizedEffectiveDate, manufactureDate and
// registrationExpiryDate even when changing only the colour. Here each rule
// applies only when the value is present.
func (g General) Validate(now time.Time) error {
	if g.TruckPlate == "" {
		return errs.NewValidationError("TRUCK_PLATE_REQUIRED", "truck plate is required", nil)
	}
	if !g.TruckType.Valid() {
		return errs.NewValidationError("TRUCK_INVALID_TYPE", "unknown truck type", nil)
	}
	if g.TrailerType != nil && !g.TrailerType.Valid() {
		return errs.NewValidationError("TRUCK_INVALID_TRAILER_TYPE", "unknown trailer type", nil)
	}
	if g.GPSProvider != nil && !g.GPSProvider.Valid() {
		return errs.NewValidationError("TRUCK_INVALID_GPS_PROVIDER", "unknown gps provider", nil)
	}
	if g.ManufactureDate != nil && g.ManufactureDate.After(now) {
		return errs.NewValidationError("TRUCK_INVALID_MANUFACTURE_DATE", "manufacture date must not be in the future", nil)
	}
	if g.SubsidizedEffectiveDate != nil && g.SubsidizedEffectiveDate.After(now) {
		return errs.NewValidationError("TRUCK_INVALID_SUBSIDIZED_DATE", "subsidized effective date must not be in the future", nil)
	}
	if g.RegistrationExpiryDate != nil && g.RegistrationExpiryDate.Before(now) {
		return errs.NewValidationError("TRUCK_INVALID_REGISTRATION_EXPIRY", "registration expiry date must not be in the past", nil)
	}
	return nil
}

// NewTruck builds a fresh Truck aggregate. Version is DB-managed (DEFAULT 1 on
// insert) and read back from the row.
func NewTruck(orgID string, in CreateTruckInput, code, actorID string) Truck {
	status := in.Status
	if status == "" {
		status = StatusActivated
	}
	return Truck{
		ID:               idutil.Uuidv7(),
		OrgID:            orgID,
		Code:             code,
		General:          in.General,
		Specification:    in.Specification,
		Additional:       in.Additional,
		Status:           status,
		Vehicle:          in.Vehicle,
		LegacyAdditional: in.LegacyAdditional,
		Attachment:       in.Attachment,
		CreatedByID:      &actorID,
		UpdatedByID:      &actorID,
		CreatedAt:        time.Now().UTC(),
		UpdatedAt:        time.Now().UTC(),
	}
}

// validateWrite applies the create/update invariants: the general block rules,
// then an optional status that must be a known value when present.
func validateWrite(g General, status Status, now time.Time) error {
	if err := g.Validate(now); err != nil {
		return err
	}
	if status != "" && !status.Valid() {
		return errs.NewValidationError("TRUCK_INVALID_STATUS", "unknown truck status", nil)
	}
	return nil
}

// Validate checks a create payload against now.
func (in CreateTruckInput) Validate(now time.Time) error {
	return validateWrite(in.General, in.Status, now)
}

// Validate checks an update payload against now.
func (in UpdateTruckInput) Validate(now time.Time) error {
	return validateWrite(in.General, in.Status, now)
}

// Update replaces the editable field set. The driver snapshot is owned by the
// driver module, not by this RPC, so the one on the row is kept rather than
// letting a client blank it. An empty status leaves the current one alone.
func (t *Truck) Update(in UpdateTruckInput) {
	general := in.General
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
}

// SoftDelete marks the truck deleted and records who did it.
func (t *Truck) SoftDelete() {
	now := time.Now().UTC()
	t.DeletedAt = &now
}

// MarkUpdated stamps the audit fields for a mutation made by actorID. Call it
// alongside every state-change method; version is bumped by the repository.
func (t *Truck) MarkUpdated(actorID string) {
	t.UpdatedAt = time.Now().UTC()
	t.UpdatedByID = &actorID
}
