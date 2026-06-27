package repository

import (
	"context"
	"errors"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/unit_load/domain"
	uldb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/unit_load/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

type unitLoadRepo struct {
	db database.Pool
	q  uldb.Querier
}

// NewPostgres returns a domain.UnitLoadRepository backed by Postgres.
func NewPostgres(db database.Pool) domain.UnitLoadRepository {
	return &unitLoadRepo{db: db, q: uldb.New()}
}

func (r *unitLoadRepo) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return r.db
}

func itemsFromPtr(p *[]byte) []byte {
	if p == nil {
		return nil
	}
	return *p
}

func itemsToPtr(b []byte) *[]byte {
	if len(b) == 0 {
		return nil
	}
	return &b
}

// rowFromGetByID maps a GetUnitLoadByIDRow value to a domain.UnitLoad.
func rowFromGetByID(row uldb.GetUnitLoadByIDRow) domain.UnitLoad {
	return domain.UnitLoad{
		ID:          row.ID,
		OrgID:       row.OrgID,
		Code:        row.Code,
		Status:      domain.UnitLoadStatus(row.Status),
		Items:       itemsFromPtr(row.Items),
		Version:     row.Version,
		CreatedByID: row.CreatedByID,
		UpdatedByID: row.UpdatedByID,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
		DeletedAt:   row.DeletedAt,
	}
}

// rowFromInsert maps an InsertUnitLoadRow value to a domain.UnitLoad.
func rowFromInsert(row uldb.InsertUnitLoadRow) domain.UnitLoad {
	return domain.UnitLoad{
		ID:          row.ID,
		OrgID:       row.OrgID,
		Code:        row.Code,
		Status:      domain.UnitLoadStatus(row.Status),
		Items:       itemsFromPtr(row.Items),
		Version:     row.Version,
		CreatedByID: row.CreatedByID,
		UpdatedByID: row.UpdatedByID,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
		DeletedAt:   row.DeletedAt,
	}
}

// rowFromUpdate maps an UpdateUnitLoadRow value to a domain.UnitLoad.
func rowFromUpdate(row uldb.UpdateUnitLoadRow) domain.UnitLoad {
	return domain.UnitLoad{
		ID:          row.ID,
		OrgID:       row.OrgID,
		Code:        row.Code,
		Status:      domain.UnitLoadStatus(row.Status),
		Items:       itemsFromPtr(row.Items),
		Version:     row.Version,
		CreatedByID: row.CreatedByID,
		UpdatedByID: row.UpdatedByID,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
		DeletedAt:   row.DeletedAt,
	}
}

func (r *unitLoadRepo) GetUnitLoadByID(ctx context.Context, id string) (*domain.UnitLoad, error) {
	db := r.getDB(ctx)
	row, err := r.q.GetUnitLoadByID(ctx, db, uldb.GetUnitLoadByIDParams{ID: id})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("UNIT_LOAD_NOT_FOUND", "unit load not found", nil)
	}
	result := rowFromGetByID(*row)
	return &result, nil
}

func (r *unitLoadRepo) InsertUnitLoad(ctx context.Context, ul *domain.UnitLoad) (*domain.UnitLoad, error) {
	db := r.getDB(ctx)
	row, err := r.q.InsertUnitLoad(ctx, db, uldb.InsertUnitLoadParams{
		ID:          ul.ID,
		OrgID:       ul.OrgID,
		Code:        ul.Code,
		Status:      uldb.UnitLoadStatus(ul.Status),
		Items:       itemsToPtr(ul.Items),
		CreatedByID: ul.CreatedByID,
		UpdatedByID: ul.UpdatedByID,
		DeletedAt:   ul.DeletedAt,
	})
	if err != nil {
		if database.IsUniqueViolation(err) {
			return nil, errs.NewDuplicateError("UNIT_LOAD_CODE_ALREADY_EXISTS", "unit load code already exists for this org", nil)
		}
		return nil, err
	}
	result := rowFromInsert(*row)
	return &result, nil
}

func (r *unitLoadRepo) RetryUpdateUnitLoad(ctx context.Context, id string, mutateFn func(*domain.UnitLoad) error) (*domain.UnitLoad, error) {
	var result *domain.UnitLoad
	err := transaction.WithTx(ctx, r.db, func(txCtx context.Context) error {
		ul, err := r.GetUnitLoadByID(txCtx, id)
		if err != nil {
			return err
		}

		if err := mutateFn(ul); err != nil {
			return err
		}

		txFromCtx := transaction.TxFromCtx(txCtx)
		updated, err := r.q.UpdateUnitLoad(txCtx, txFromCtx, uldb.UpdateUnitLoadParams{
			ID:          ul.ID,
			Status:      uldb.UnitLoadStatus(ul.Status),
			Items:       itemsToPtr(ul.Items),
			UpdatedByID: ul.UpdatedByID,
			DeletedAt:   ul.DeletedAt,
			Version:     ul.Version,
		})
		if err != nil {
			// UPDATE ... RETURNING yields no row when id+version don't match
			// (sqlc emits raw ErrNoRows for non-SELECT :one), i.e. another
			// transaction bumped the version first → retryable conflict.
			if errors.Is(err, database.ErrNoRows) {
				return errs.NewConflictError("UNIT_LOAD_UPDATE_CONFLICT", "unit load was updated by another transaction, please retry", nil)
			}
			return err
		}

		mapped := rowFromUpdate(*updated)
		result = &mapped
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
