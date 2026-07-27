package usecase

import (
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/truck/domain"
	truckdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/truck/repository/db"
)

// rowToOutput maps a truck row straight onto the response shape. The read path
// never builds the aggregate, so this does not go through domain.ToOutput.
func rowToOutput(row truckdb.Truck) domain.TruckOutput {
	out := domain.TruckOutput{
		ID:    row.ID,
		OrgID: row.OrgID,
		Code:  row.Code,
		General: domain.GeneralOutput{
			TruckPlate:              row.TruckPlate,
			TruckType:               string(row.TruckType),
			Brand:                   derefStr(row.Brand),
			TruckModel:              derefStr(row.TruckModel),
			ManufactureDate:         row.ManufactureDate,
			Color:                   derefStr(row.Color),
			EngineNumber:            derefStr(row.EngineNumber),
			ChassisNumber:           derefStr(row.ChassisNumber),
			RegistrationCapacity:    derefFloat(row.RegistrationCapacity),
			RegistrationNumber:      derefStr(row.RegistrationNumber),
			RegistrationExpiryDate:  row.RegistrationExpiryDate,
			SubsidizedEffectiveDate: row.SubsidizedEffectiveDate,
			Driver:                  derefBytes(row.Driver),
		},
		Specification: domain.SpecificationOutput{
			CapacityByTon: derefFloat(row.CapacityByTon),
			CapacityByCBM: derefFloat(row.CapacityByCbm),
			CargoLength:   derefFloat(row.CargoLength),
			SupportFuel:   derefFloat(row.SupportFuel),
		},
		Additional: domain.AdditionalOutput{
			OperationParty:          derefStr(row.OperationParty),
			PhysicalInsuranceNo:     derefStr(row.PhysicalInsuranceNo),
			PhysicalInsuranceExpiry: row.PhysicalInsuranceExpiry,
			BankExpiry:              row.BankExpiry,
		},
		Status:           string(row.Status),
		Vehicle:          derefBytes(row.Vehicle),
		LegacyAdditional: derefBytes(row.Additional),
		Attachment:       derefBytes(row.Attachment),
		CreatedAt:        row.CreatedAt,
		UpdatedAt:        row.UpdatedAt,
		Version:          row.Version,
	}
	if row.TrailerType != nil {
		out.General.TrailerType = string(*row.TrailerType)
	}
	if row.GpsProvider != nil {
		out.General.GPSProvider = string(*row.GpsProvider)
	}
	return out
}

// dbFilter translates the domain filter into the sqlc params shared by
// ListTrucks, CountTrucks and AllTrucks; nil members skip their clause.
type dbFilter struct {
	truckType   *truckdb.TruckType
	truckTypes  []string
	trailerType *truckdb.TrailerType
	status      *truckdb.TruckStatus
	ignoreIDs   []string
}

func toDBFilter(f domain.TruckFilter) dbFilter {
	out := dbFilter{truckTypes: f.TruckTypes, ignoreIDs: f.IgnoreIDs}
	if f.TruckType != nil {
		v := truckdb.TruckType(*f.TruckType)
		out.truckType = &v
	}
	if f.TrailerType != nil {
		v := truckdb.TrailerType(*f.TrailerType)
		out.trailerType = &v
	}
	if f.Status != nil {
		v := truckdb.TruckStatus(*f.Status)
		out.status = &v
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
