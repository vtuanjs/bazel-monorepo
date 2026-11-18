package repository

import (
	"context"
	"errors"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/warehouse/domain"
	warehousedb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/warehouse/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

type warehouseLocationRepo struct {
	db database.Pool
	q  warehousedb.Querier
}

func NewLocationPostgres(db database.Pool) domain.WarehouseLocationRepository {
	return &warehouseLocationRepo{db: db, q: warehousedb.New()}
}

func (r *warehouseLocationRepo) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return r.db
}

func locationRowToDomain(row warehousedb.WarehouseLocation) domain.WarehouseLocation {
	return domain.WarehouseLocation{
		ID:              row.ID,
		OrgID:           row.OrgID,
		WarehouseZoneID: row.WarehouseZoneID,
		Name:            row.Name,
		Code:            row.Code,
		RowNo:           row.RowNo,
		ColumnNo:        row.ColumnNo,
		LevelNo:         row.LevelNo,
		Remark:          row.Remark,
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
		CreatedByID:     row.CreatedByID,
		UpdatedByID:     row.UpdatedByID,
		DeletedAt:       row.DeletedAt,
		Version:         row.Version,
	}
}

func (r *warehouseLocationRepo) GetWarehouseLocationByID(ctx context.Context, id, orgID string) (*domain.WarehouseLocation, error) {
	row, err := r.q.GetWarehouseLocationByID(ctx, r.getDB(ctx), warehousedb.GetWarehouseLocationByIDParams{ID: id, OrgID: orgID})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("WAREHOUSE_LOCATION_NOT_FOUND", "warehouse location not found", nil)
	}
	result := locationRowToDomain(*row)
	return &result, nil
}

func (r *warehouseLocationRepo) InsertWarehouseLocation(ctx context.Context, wl *domain.WarehouseLocation) (*domain.WarehouseLocation, error) {
	row, err := r.q.InsertWarehouseLocation(ctx, r.getDB(ctx), warehousedb.InsertWarehouseLocationParams{
		ID:              wl.ID,
		OrgID:           wl.OrgID,
		WarehouseZoneID: wl.WarehouseZoneID,
		Name:            wl.Name,
		Code:            wl.Code,
		RowNo:           wl.RowNo,
		ColumnNo:        wl.ColumnNo,
		LevelNo:         wl.LevelNo,
		Remark:          wl.Remark,
		CreatedByID:     wl.CreatedByID,
		UpdatedByID:     wl.UpdatedByID,
	})
	if err != nil {
		if database.IsUniqueViolation(err) {
			return nil, errs.NewDuplicateError("WAREHOUSE_LOCATION_CODE_ALREADY_EXISTS", "warehouse location code already exists in this zone", nil)
		}
		return nil, err
	}
	result := locationRowToDomain(*row)
	return &result, nil
}

func (r *warehouseLocationRepo) RetryUpdateWarehouseLocation(ctx context.Context, id, orgID string, mutateFn func(*domain.WarehouseLocation) error) (*domain.WarehouseLocation, error) {
	var result *domain.WarehouseLocation
	err := database.WithRetry(ctx, func() error {
		wl, err := r.GetWarehouseLocationByID(ctx, id, orgID)
		if err != nil {
			return err
		}
		if err := mutateFn(wl); err != nil {
			return err
		}

		db := r.getDB(ctx)
		var updated *warehousedb.WarehouseLocation
		if wl.DeletedAt != nil {
			updated, err = r.q.DeleteWarehouseLocation(ctx, db, warehousedb.DeleteWarehouseLocationParams{
				UpdatedAt:   wl.UpdatedAt,
				DeletedAt:   wl.DeletedAt,
				ID:          wl.ID,
				OrgID:       wl.OrgID,
				UpdatedByID: wl.UpdatedByID,
				Version:     wl.Version,
				NewVersion:  wl.Version + 1,
			})
		} else {
			updated, err = r.q.UpdateWarehouseLocation(ctx, db, warehousedb.UpdateWarehouseLocationParams{
				UpdatedAt:   wl.UpdatedAt,
				ID:          wl.ID,
				OrgID:       wl.OrgID,
				Name:        wl.Name,
				RowNo:       wl.RowNo,
				ColumnNo:    wl.ColumnNo,
				LevelNo:     wl.LevelNo,
				Remark:      wl.Remark,
				UpdatedByID: wl.UpdatedByID,
				Version:     wl.Version,
				NewVersion:  wl.Version + 1,
			})
		}
		if err != nil {
			if errors.Is(err, database.ErrNoRows) {
				return errs.NewConcurrentUpdateError("WAREHOUSE_LOCATION_UPDATE_CONFLICT", "warehouse location was updated by another transaction, please retry", nil)
			}
			if database.IsUniqueViolation(err) {
				return errs.NewDuplicateError("WAREHOUSE_LOCATION_CODE_ALREADY_EXISTS", "warehouse location code already exists in this zone", nil)
			}
			return err
		}
		mapped := locationRowToDomain(*updated)
		result = &mapped
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
