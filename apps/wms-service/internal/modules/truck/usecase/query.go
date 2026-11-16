package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/truck/domain"
	truckdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/truck/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func (q *query) GetTruck(ctx context.Context, id, orgID string) (*domain.TruckOutput, error) {
	row, err := q.q.GetTruckByID(ctx, q.getDB(ctx), truckdb.GetTruckByIDParams{ID: id, OrgID: orgID})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("TRUCK_NOT_FOUND", "truck not found", nil)
	}
	out := rowToOutput(*row)
	return &out, nil
}

func (q *query) ListTrucks(ctx context.Context, in domain.ListTrucksInput) ([]domain.TruckOutput, int32, error) {
	db := q.getDB(ctx)

	f := toDBFilter(in.Filter)
	search := optionalStr(in.Search)

	total, err := q.q.CountTrucks(ctx, db, truckdb.CountTrucksParams{
		OrgID:                  in.OrgID,
		TruckType:              f.truckType,
		TruckTypes:             f.truckTypes,
		TrailerType:            f.trailerType,
		Status:                 f.status,
		IgnoreIds:              f.ignoreIDs,
		CapacityMin:            in.Filter.CapacityMin,
		CapacityMax:            in.Filter.CapacityMax,
		CbmMin:                 in.Filter.CBMMin,
		CbmMax:                 in.Filter.CBMMax,
		RegistrationExpiryFrom: in.Filter.RegistrationExpiryFrom,
		RegistrationExpiryTo:   in.Filter.RegistrationExpiryTo,
		InsuranceExpiryFrom:    in.Filter.InsuranceExpiryFrom,
		InsuranceExpiryTo:      in.Filter.InsuranceExpiryTo,
		BankExpiryFrom:         in.Filter.BankExpiryFrom,
		BankExpiryTo:           in.Filter.BankExpiryTo,
		CreatedFrom:            in.Filter.CreatedFrom,
		CreatedTo:              in.Filter.CreatedTo,
		Search:                 search,
	})
	if err != nil {
		return nil, 0, err
	}

	rows, err := q.q.ListTrucks(ctx, db, truckdb.ListTrucksParams{
		OrgID:                  in.OrgID,
		TruckType:              f.truckType,
		TruckTypes:             f.truckTypes,
		TrailerType:            f.trailerType,
		Status:                 f.status,
		IgnoreIds:              f.ignoreIDs,
		CapacityMin:            in.Filter.CapacityMin,
		CapacityMax:            in.Filter.CapacityMax,
		CbmMin:                 in.Filter.CBMMin,
		CbmMax:                 in.Filter.CBMMax,
		RegistrationExpiryFrom: in.Filter.RegistrationExpiryFrom,
		RegistrationExpiryTo:   in.Filter.RegistrationExpiryTo,
		InsuranceExpiryFrom:    in.Filter.InsuranceExpiryFrom,
		InsuranceExpiryTo:      in.Filter.InsuranceExpiryTo,
		BankExpiryFrom:         in.Filter.BankExpiryFrom,
		BankExpiryTo:           in.Filter.BankExpiryTo,
		CreatedFrom:            in.Filter.CreatedFrom,
		CreatedTo:              in.Filter.CreatedTo,
		Search:                 search,
		Lmt:                    in.Limit,
		Off:                    in.Offset,
	})
	if err != nil {
		return nil, 0, err
	}

	out := make([]domain.TruckOutput, len(rows))
	for i, row := range rows {
		out[i] = rowToOutput(row)
	}
	return out, int32(total), nil
}

// AllTrucks is the unpaged list. Matching legacy `listNoPaging`, it applies only
// the cheap equality filters — the capacity and date-range filters are
// list-only.
func (q *query) AllTrucks(ctx context.Context, in domain.AllTrucksInput) ([]domain.TruckOutput, error) {
	db := q.getDB(ctx)

	f := toDBFilter(in.Filter)

	rows, err := q.q.AllTrucks(ctx, db, truckdb.AllTrucksParams{
		OrgID:       in.OrgID,
		TruckType:   f.truckType,
		TruckTypes:  f.truckTypes,
		TrailerType: f.trailerType,
		Status:      f.status,
		IgnoreIds:   f.ignoreIDs,
		Search:      optionalStr(in.Search),
	})
	if err != nil {
		return nil, err
	}

	out := make([]domain.TruckOutput, len(rows))
	for i, row := range rows {
		out[i] = rowToOutput(row)
	}
	return out, nil
}

// GetTrucksByCodes resolves trucks by business code (legacy GetTrucksByNoQuery,
// a mediator query used by the TMS import flow). Only ACTIVATED trucks match.
// An empty code list short-circuits — the query would otherwise scan the org.
func (q *query) GetTrucksByCodes(ctx context.Context, orgID string, codes []string) ([]domain.TruckOutput, error) {
	if len(codes) == 0 {
		return nil, nil
	}

	rows, err := q.q.GetTrucksByCodes(ctx, q.getDB(ctx), truckdb.GetTrucksByCodesParams{
		OrgID: orgID,
		Codes: codes,
	})
	if err != nil {
		return nil, err
	}

	out := make([]domain.TruckOutput, len(rows))
	for i, row := range rows {
		out[i] = rowToOutput(row)
	}
	return out, nil
}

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
