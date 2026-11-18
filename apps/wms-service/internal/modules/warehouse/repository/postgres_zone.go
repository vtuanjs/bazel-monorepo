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

type warehouseZoneRepo struct {
	db database.Pool
	q  warehousedb.Querier
}

func NewZonePostgres(db database.Pool) domain.WarehouseZoneRepository {
	return &warehouseZoneRepo{db: db, q: warehousedb.New()}
}

func (r *warehouseZoneRepo) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return r.db
}

func zoneRowToDomain(row warehousedb.WarehouseZone) domain.WarehouseZone {
	return domain.WarehouseZone{
		ID:           row.ID,
		OrgID:        row.OrgID,
		Name:         row.Name,
		Code:         row.Code,
		Remark:       row.Remark,
		TotalRows:    row.TotalRows,
		TotalColumns: row.TotalColumns,
		TotalLevels:  row.TotalLevels,
		CreatedAt:    row.CreatedAt,
		UpdatedAt:    row.UpdatedAt,
		CreatedByID:  row.CreatedByID,
		UpdatedByID:  row.UpdatedByID,
		DeletedAt:    row.DeletedAt,
		Version:      row.Version,
	}
}

func (r *warehouseZoneRepo) GetWarehouseZoneByID(ctx context.Context, id, orgID string) (*domain.WarehouseZone, error) {
	row, err := r.q.GetWarehouseZoneByID(ctx, r.getDB(ctx), warehousedb.GetWarehouseZoneByIDParams{ID: id, OrgID: orgID})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("WAREHOUSE_ZONE_NOT_FOUND", "warehouse zone not found", nil)
	}
	result := zoneRowToDomain(*row)
	return &result, nil
}

func (r *warehouseZoneRepo) InsertWarehouseZone(ctx context.Context, wz *domain.WarehouseZone) (*domain.WarehouseZone, error) {
	row, err := r.q.InsertWarehouseZone(ctx, r.getDB(ctx), warehousedb.InsertWarehouseZoneParams{
		ID:           wz.ID,
		OrgID:        wz.OrgID,
		Name:         wz.Name,
		Code:         wz.Code,
		Remark:       wz.Remark,
		TotalRows:    wz.TotalRows,
		TotalColumns: wz.TotalColumns,
		TotalLevels:  wz.TotalLevels,
		CreatedByID:  wz.CreatedByID,
		UpdatedByID:  wz.UpdatedByID,
	})
	if err != nil {
		if database.IsUniqueViolation(err) {
			return nil, errs.NewDuplicateError("WAREHOUSE_ZONE_CODE_ALREADY_EXISTS", "warehouse zone code already exists in this org", nil)
		}
		return nil, err
	}
	result := zoneRowToDomain(*row)
	return &result, nil
}

func (r *warehouseZoneRepo) RetryUpdateWarehouseZone(ctx context.Context, id, orgID string, mutateFn func(*domain.WarehouseZone) error) (*domain.WarehouseZone, error) {
	var result *domain.WarehouseZone
	err := database.WithRetry(ctx, func() error {
		wz, err := r.GetWarehouseZoneByID(ctx, id, orgID)
		if err != nil {
			return err
		}
		if err := mutateFn(wz); err != nil {
			return err
		}

		db := r.getDB(ctx)
		var updated *warehousedb.WarehouseZone
		if wz.DeletedAt != nil {
			updated, err = r.q.DeleteWarehouseZone(ctx, db, warehousedb.DeleteWarehouseZoneParams{
				UpdatedAt:   wz.UpdatedAt,
				DeletedAt:   wz.DeletedAt,
				ID:          wz.ID,
				OrgID:       wz.OrgID,
				UpdatedByID: wz.UpdatedByID,
				Version:     wz.Version,
				NewVersion:  wz.Version + 1,
			})
		} else {
			updated, err = r.q.UpdateWarehouseZone(ctx, db, warehousedb.UpdateWarehouseZoneParams{
				UpdatedAt:    wz.UpdatedAt,
				ID:           wz.ID,
				OrgID:        wz.OrgID,
				Name:         wz.Name,
				Remark:       wz.Remark,
				TotalRows:    wz.TotalRows,
				TotalColumns: wz.TotalColumns,
				TotalLevels:  wz.TotalLevels,
				UpdatedByID:  wz.UpdatedByID,
				Version:      wz.Version,
				NewVersion:   wz.Version + 1,
			})
		}
		if err != nil {
			if errors.Is(err, database.ErrNoRows) {
				return errs.NewConcurrentUpdateError("WAREHOUSE_ZONE_UPDATE_CONFLICT", "warehouse zone was updated by another transaction, please retry", nil)
			}
			if database.IsUniqueViolation(err) {
				return errs.NewDuplicateError("WAREHOUSE_ZONE_CODE_ALREADY_EXISTS", "warehouse zone code already exists in this org", nil)
			}
			return err
		}
		mapped := zoneRowToDomain(*updated)
		result = &mapped
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
