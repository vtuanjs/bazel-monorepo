package repository

import (
	"context"
	"errors"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/truck/domain"
	truckdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/truck/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

type truckRepo struct {
	db database.Pool
	q  truckdb.Querier
}

func NewPostgres(db database.Pool) domain.TruckRepository {
	return &truckRepo{db: db, q: truckdb.New()}
}

func (r *truckRepo) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return r.db
}

func rowToDomain(row truckdb.Truck) domain.Truck {
	t := domain.Truck{
		ID:    row.ID,
		OrgID: row.OrgID,
		Code:  row.Code,
		General: domain.General{
			TruckPlate:              row.TruckPlate,
			TruckType:               domain.Type(row.TruckType),
			Brand:                   row.Brand,
			TruckModel:              row.TruckModel,
			ManufactureDate:         row.ManufactureDate,
			Color:                   row.Color,
			EngineNumber:            row.EngineNumber,
			ChassisNumber:           row.ChassisNumber,
			RegistrationCapacity:    row.RegistrationCapacity,
			RegistrationNumber:      row.RegistrationNumber,
			RegistrationExpiryDate:  row.RegistrationExpiryDate,
			SubsidizedEffectiveDate: row.SubsidizedEffectiveDate,
			Driver:                  row.Driver,
		},
		Specification: domain.Specification{
			CapacityByTon: row.CapacityByTon,
			CapacityByCBM: row.CapacityByCbm,
			CargoLength:   row.CargoLength,
			SupportFuel:   row.SupportFuel,
		},
		Additional: domain.Additional{
			OperationParty:          row.OperationParty,
			PhysicalInsuranceNo:     row.PhysicalInsuranceNo,
			PhysicalInsuranceExpiry: row.PhysicalInsuranceExpiry,
			BankExpiry:              row.BankExpiry,
		},
		Status:           domain.Status(row.Status),
		Vehicle:          row.Vehicle,
		LegacyAdditional: row.Additional,
		Attachment:       row.Attachment,
		CreatedAt:        row.CreatedAt,
		UpdatedAt:        row.UpdatedAt,
		CreatedByID:      row.CreatedByID,
		UpdatedByID:      row.UpdatedByID,
		DeletedAt:        row.DeletedAt,
		Version:          row.Version,
	}
	if row.TrailerType != nil {
		v := domain.TrailerType(*row.TrailerType)
		t.General.TrailerType = &v
	}
	if row.GpsProvider != nil {
		v := domain.GPSProvider(*row.GpsProvider)
		t.General.GPSProvider = &v
	}
	return t
}

// dbTrailerType / dbGPSProvider convert the optional domain enums back to their
// sqlc counterparts; nil stays nil (SQL NULL).
func dbTrailerType(v *domain.TrailerType) *truckdb.TrailerType {
	if v == nil {
		return nil
	}
	out := truckdb.TrailerType(*v)
	return &out
}

func dbGPSProvider(v *domain.GPSProvider) *truckdb.TruckGpsProvider {
	if v == nil {
		return nil
	}
	out := truckdb.TruckGpsProvider(*v)
	return &out
}

func (r *truckRepo) GetTruckByID(ctx context.Context, id, orgID string) (*domain.Truck, error) {
	row, err := r.q.GetTruckByID(ctx, r.getDB(ctx), truckdb.GetTruckByIDParams{ID: id, OrgID: orgID})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("TRUCK_NOT_FOUND", "truck not found", nil)
	}
	result := rowToDomain(*row)
	return &result, nil
}

func (r *truckRepo) InsertTruck(ctx context.Context, t *domain.Truck) (*domain.Truck, error) {
	row, err := r.q.InsertTruck(ctx, r.getDB(ctx), truckdb.InsertTruckParams{
		ID:                      t.ID,
		OrgID:                   t.OrgID,
		Code:                    t.Code,
		TruckPlate:              t.General.TruckPlate,
		TruckType:               truckdb.TruckType(t.General.TruckType),
		TrailerType:             dbTrailerType(t.General.TrailerType),
		Brand:                   t.General.Brand,
		TruckModel:              t.General.TruckModel,
		ManufactureDate:         t.General.ManufactureDate,
		Color:                   t.General.Color,
		EngineNumber:            t.General.EngineNumber,
		ChassisNumber:           t.General.ChassisNumber,
		GpsProvider:             dbGPSProvider(t.General.GPSProvider),
		RegistrationCapacity:    t.General.RegistrationCapacity,
		RegistrationNumber:      t.General.RegistrationNumber,
		RegistrationExpiryDate:  t.General.RegistrationExpiryDate,
		SubsidizedEffectiveDate: t.General.SubsidizedEffectiveDate,
		CapacityByTon:           t.Specification.CapacityByTon,
		CapacityByCbm:           t.Specification.CapacityByCBM,
		CargoLength:             t.Specification.CargoLength,
		SupportFuel:             t.Specification.SupportFuel,
		Status:                  truckdb.TruckStatus(t.Status),
		OperationParty:          t.Additional.OperationParty,
		PhysicalInsuranceNo:     t.Additional.PhysicalInsuranceNo,
		PhysicalInsuranceExpiry: t.Additional.PhysicalInsuranceExpiry,
		BankExpiry:              t.Additional.BankExpiry,
		Driver:                  t.General.Driver,
		Vehicle:                 t.Vehicle,
		Additional:              t.LegacyAdditional,
		Attachment:              t.Attachment,
		CreatedByID:             t.CreatedByID,
		UpdatedByID:             t.UpdatedByID,
	})
	if err != nil {
		if database.IsUniqueViolation(err) {
			return nil, errs.NewDuplicateError("TRUCK_ALREADY_EXISTS", "a truck with this plate or code already exists", nil)
		}
		return nil, err
	}
	result := rowToDomain(*row)
	return &result, nil
}

func (r *truckRepo) RetryUpdateTruck(ctx context.Context, id, orgID string, mutateFn func(*domain.Truck) error) (*domain.Truck, error) {
	var result *domain.Truck
	err := database.WithRetry(ctx, func() error {
		t, err := r.GetTruckByID(ctx, id, orgID)
		if err != nil {
			return err
		}

		if err := mutateFn(t); err != nil {
			return err
		}

		var updated *truckdb.Truck
		if t.DeletedAt != nil {
			// soft delete path
			updated, err = r.q.DeleteTruck(ctx, r.getDB(ctx), truckdb.DeleteTruckParams{
				UpdatedAt:   t.UpdatedAt,
				DeletedAt:   t.DeletedAt,
				ID:          t.ID,
				OrgID:       t.OrgID,
				UpdatedByID: t.UpdatedByID,
				Version:     t.Version,
				NewVersion:  t.Version + 1,
			})
		} else {
			// update path
			updated, err = r.q.UpdateTruck(ctx, r.getDB(ctx), truckdb.UpdateTruckParams{
				UpdatedAt:               t.UpdatedAt,
				ID:                      t.ID,
				OrgID:                   t.OrgID,
				TruckPlate:              t.General.TruckPlate,
				TruckType:               truckdb.TruckType(t.General.TruckType),
				TrailerType:             dbTrailerType(t.General.TrailerType),
				Brand:                   t.General.Brand,
				TruckModel:              t.General.TruckModel,
				ManufactureDate:         t.General.ManufactureDate,
				Color:                   t.General.Color,
				EngineNumber:            t.General.EngineNumber,
				ChassisNumber:           t.General.ChassisNumber,
				GpsProvider:             dbGPSProvider(t.General.GPSProvider),
				RegistrationCapacity:    t.General.RegistrationCapacity,
				RegistrationNumber:      t.General.RegistrationNumber,
				RegistrationExpiryDate:  t.General.RegistrationExpiryDate,
				SubsidizedEffectiveDate: t.General.SubsidizedEffectiveDate,
				CapacityByTon:           t.Specification.CapacityByTon,
				CapacityByCbm:           t.Specification.CapacityByCBM,
				CargoLength:             t.Specification.CargoLength,
				SupportFuel:             t.Specification.SupportFuel,
				Status:                  truckdb.TruckStatus(t.Status),
				OperationParty:          t.Additional.OperationParty,
				PhysicalInsuranceNo:     t.Additional.PhysicalInsuranceNo,
				PhysicalInsuranceExpiry: t.Additional.PhysicalInsuranceExpiry,
				BankExpiry:              t.Additional.BankExpiry,
				Driver:                  t.General.Driver,
				Vehicle:                 t.Vehicle,
				Additional:              t.LegacyAdditional,
				Attachment:              t.Attachment,
				UpdatedByID:             t.UpdatedByID,
				Version:                 t.Version,
				NewVersion:              t.Version + 1,
			})
		}

		if err != nil {
			// UPDATE/DELETE ... RETURNING yields no row when id+version don't match
			if errors.Is(err, database.ErrNoRows) {
				return errs.NewConcurrentUpdateError("TRUCK_UPDATE_CONFLICT", "truck was updated by another transaction, please retry", nil)
			}
			if database.IsUniqueViolation(err) {
				return errs.NewDuplicateError("TRUCK_ALREADY_EXISTS", "a truck with this plate or code already exists", nil)
			}
			return err
		}

		mapped := rowToDomain(*updated)
		result = &mapped
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
