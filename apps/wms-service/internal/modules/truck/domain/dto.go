package domain

import "time"

type CreateTruckInput struct {
	OrgID            string
	General          General
	Specification    Specification
	Additional       Additional
	Status           Status
	Vehicle          *[]byte
	LegacyAdditional *[]byte
	Attachment       *[]byte
}

type UpdateTruckInput struct {
	ID               string
	OrgID            string
	General          General
	Specification    Specification
	Additional       Additional
	Status           Status
	Vehicle          *[]byte
	LegacyAdditional *[]byte
	Attachment       *[]byte
	Version          int32
}

type DeleteTruckInput struct {
	ID      string
	OrgID   string
	Version int32
}

// TruckFilter is the shared filter set behind ListTrucks, AllTrucks and
// ExportTrucks (legacy ListTruckFilter).
type TruckFilter struct {
	TruckType              *Type
	TruckTypes             []string
	TrailerType            *TrailerType
	Status                 *Status
	IgnoreIDs              []string
	CapacityMin            *float64
	CapacityMax            *float64
	CBMMin                 *float64
	CBMMax                 *float64
	RegistrationExpiryFrom *time.Time
	RegistrationExpiryTo   *time.Time
	InsuranceExpiryFrom    *time.Time
	InsuranceExpiryTo      *time.Time
	BankExpiryFrom         *time.Time
	BankExpiryTo           *time.Time
	CreatedFrom            *time.Time
	CreatedTo              *time.Time
}

type ListTrucksInput struct {
	OrgID  string
	Search string
	Filter TruckFilter
	Limit  int32
	Offset int32
}

type AllTrucksInput struct {
	OrgID  string
	Search string
	Filter TruckFilter
}

// GeneralOutput mirrors General with the optional fields flattened to values,
// matching how the transport layer renders them.
type GeneralOutput struct {
	TruckPlate              string
	TruckType               string
	TrailerType             string
	Brand                   string
	TruckModel              string
	ManufactureDate         *time.Time
	Color                   string
	EngineNumber            string
	ChassisNumber           string
	GPSProvider             string
	RegistrationCapacity    float64
	RegistrationNumber      string
	RegistrationExpiryDate  *time.Time
	SubsidizedEffectiveDate *time.Time
	Driver                  []byte
}

type SpecificationOutput struct {
	CapacityByTon float64
	CapacityByCBM float64
	CargoLength   float64
	SupportFuel   float64
}

type AdditionalOutput struct {
	OperationParty          string
	PhysicalInsuranceNo     string
	PhysicalInsuranceExpiry *time.Time
	BankExpiry              *time.Time
}

type TruckOutput struct {
	ID               string
	OrgID            string
	Code             string
	General          GeneralOutput
	Specification    SpecificationOutput
	Additional       AdditionalOutput
	Status           string
	Vehicle          []byte
	LegacyAdditional []byte
	Attachment       []byte
	CreatedAt        time.Time
	UpdatedAt        time.Time
	Version          int32
}

// ToOutput maps the aggregate onto its response shape. Returns nil for a nil
// truck so callers can guard on the repository error first.
func ToOutput(t *Truck) *TruckOutput {
	if t == nil {
		return nil
	}
	out := TruckOutput{
		ID:    t.ID,
		OrgID: t.OrgID,
		Code:  t.Code,
		General: GeneralOutput{
			TruckPlate:              t.General.TruckPlate,
			TruckType:               string(t.General.TruckType),
			Brand:                   derefStr(t.General.Brand),
			TruckModel:              derefStr(t.General.TruckModel),
			ManufactureDate:         t.General.ManufactureDate,
			Color:                   derefStr(t.General.Color),
			EngineNumber:            derefStr(t.General.EngineNumber),
			ChassisNumber:           derefStr(t.General.ChassisNumber),
			RegistrationCapacity:    derefFloat(t.General.RegistrationCapacity),
			RegistrationNumber:      derefStr(t.General.RegistrationNumber),
			RegistrationExpiryDate:  t.General.RegistrationExpiryDate,
			SubsidizedEffectiveDate: t.General.SubsidizedEffectiveDate,
			Driver:                  derefBytes(t.General.Driver),
		},
		Specification: SpecificationOutput{
			CapacityByTon: derefFloat(t.Specification.CapacityByTon),
			CapacityByCBM: derefFloat(t.Specification.CapacityByCBM),
			CargoLength:   derefFloat(t.Specification.CargoLength),
			SupportFuel:   derefFloat(t.Specification.SupportFuel),
		},
		Additional: AdditionalOutput{
			OperationParty:          derefStr(t.Additional.OperationParty),
			PhysicalInsuranceNo:     derefStr(t.Additional.PhysicalInsuranceNo),
			PhysicalInsuranceExpiry: t.Additional.PhysicalInsuranceExpiry,
			BankExpiry:              t.Additional.BankExpiry,
		},
		Status:           string(t.Status),
		Vehicle:          derefBytes(t.Vehicle),
		LegacyAdditional: derefBytes(t.LegacyAdditional),
		Attachment:       derefBytes(t.Attachment),
		CreatedAt:        t.CreatedAt,
		UpdatedAt:        t.UpdatedAt,
		Version:          t.Version,
	}
	if t.General.TrailerType != nil {
		out.General.TrailerType = string(*t.General.TrailerType)
	}
	if t.General.GPSProvider != nil {
		out.General.GPSProvider = string(*t.General.GPSProvider)
	}
	return &out
}

func derefStr(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

func derefFloat(v *float64) float64 {
	if v == nil {
		return 0
	}
	return *v
}

func derefBytes(v *[]byte) []byte {
	if v == nil {
		return nil
	}
	return *v
}
