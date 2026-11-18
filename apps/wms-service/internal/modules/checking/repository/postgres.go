package repository

import (
	"context"
	"errors"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/checking/domain"
	checkdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/checking/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

type checkingRepo struct {
	db database.Pool
	q  checkdb.Querier
}

func NewPostgres(db database.Pool) domain.CheckingRepository {
	return &checkingRepo{db: db, q: checkdb.New()}
}

func (r *checkingRepo) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return r.db
}

func rowToDomain(row checkdb.Checking) domain.Checking {
	return domain.Checking{
		ID:           row.ID,
		OrgID:        row.OrgID,
		Code:         row.Code,
		Status:       domain.CheckingStatus(row.Status),
		VehiclePlate: row.VehiclePlate,
		DriverName:   row.DriverName,
		DriverPhone:  row.DriverPhone,
		DriverIDNo:   row.DriverIDNo,
		ScheduledAt:  row.ScheduledAt,
		CheckedAt:    row.CheckedAt,
		Remark:       row.Remark,
		CreatedByID:  val.DerefStr(row.CreatedByID),
		UpdatedByID:  val.DerefStr(row.UpdatedByID),
		CreatedAt:    row.CreatedAt,
		UpdatedAt:    row.UpdatedAt,
		DeletedAt:    row.DeletedAt,
		Version:      row.Version,
	}
}

func (r *checkingRepo) GetCheckingByID(ctx context.Context, id, orgID string) (*domain.Checking, error) {
	db := r.getDB(ctx)
	row, err := r.q.GetCheckingByID(ctx, db, checkdb.GetCheckingByIDParams{ID: id, OrgID: orgID})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("CHECKING_NOT_FOUND", "checking not found", nil)
	}
	result := rowToDomain(*row)
	return &result, nil
}

func (r *checkingRepo) InsertChecking(ctx context.Context, c *domain.Checking) (*domain.Checking, error) {
	db := r.getDB(ctx)
	row, err := r.q.InsertChecking(ctx, db, checkdb.InsertCheckingParams{
		ID:           c.ID,
		OrgID:        c.OrgID,
		Code:         c.Code,
		Status:       checkdb.CheckingStatus(c.Status),
		VehiclePlate: c.VehiclePlate,
		DriverName:   c.DriverName,
		DriverPhone:  c.DriverPhone,
		DriverIDNo:   c.DriverIDNo,
		ScheduledAt:  c.ScheduledAt,
		Remark:       c.Remark,
		CreatedByID:  val.PtrStr(c.CreatedByID),
		UpdatedByID:  val.PtrStr(c.UpdatedByID),
	})
	if err != nil {
		if database.IsUniqueViolation(err) {
			return nil, errs.NewDuplicateError("CHECKING_CODE_ALREADY_EXISTS", "checking code already exists in this org", nil)
		}
		return nil, err
	}
	result := rowToDomain(*row)
	return &result, nil
}

func (r *checkingRepo) RetryUpdateChecking(ctx context.Context, id, orgID string, mutateFn func(*domain.Checking) error) (*domain.Checking, error) {
	var result *domain.Checking
	err := database.WithRetry(ctx, func() error {
		c, err := r.GetCheckingByID(ctx, id, orgID)
		if err != nil {
			return err
		}

		if err := mutateFn(c); err != nil {
			return err
		}

		var updated *checkdb.Checking
		if c.DeletedAt != nil {
			updated, err = r.q.DeleteChecking(ctx, r.getDB(ctx), checkdb.DeleteCheckingParams{
				UpdatedAt:   c.UpdatedAt,
				DeletedAt:   c.DeletedAt,
				ID:          c.ID,
				OrgID:       c.OrgID,
				UpdatedByID: val.PtrStr(c.UpdatedByID),
				Version:     c.Version,
				NewVersion:  c.Version + 1,
			})
		} else {
			updated, err = r.q.UpdateChecking(ctx, r.getDB(ctx), checkdb.UpdateCheckingParams{
				UpdatedAt:    c.UpdatedAt,
				ID:           c.ID,
				OrgID:        c.OrgID,
				Status:       checkdb.CheckingStatus(c.Status),
				VehiclePlate: c.VehiclePlate,
				DriverName:   c.DriverName,
				DriverPhone:  c.DriverPhone,
				DriverIDNo:   c.DriverIDNo,
				ScheduledAt:  c.ScheduledAt,
				CheckedAt:    c.CheckedAt,
				Remark:       c.Remark,
				UpdatedByID:  val.PtrStr(c.UpdatedByID),
				Version:      c.Version,
				NewVersion:   c.Version + 1,
			})
		}

		if err != nil {
			if errors.Is(err, database.ErrNoRows) {
				return errs.NewConcurrentUpdateError("CHECKING_UPDATE_CONFLICT", "checking was updated by another transaction, please retry", nil)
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
