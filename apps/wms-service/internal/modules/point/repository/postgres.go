package repository

import (
	"context"
	"errors"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/point/domain"
	pgdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/point/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

type pointRepo struct {
	db database.Pool
	q  pgdb.Querier
}

func NewPostgres(db database.Pool) domain.PointRepository {
	return &pointRepo{db: db, q: pgdb.New()}
}

func (r *pointRepo) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return r.db
}

func rowToDomain(row pgdb.Point) domain.Point {
	return domain.Point{
		ID:          row.ID,
		OrgID:       row.OrgID,
		Name:        row.Name,
		Code:        row.Code,
		Latitude:    row.Latitude,
		Longitude:   row.Longitude,
		Address:     row.Address,
		Remark:      row.Remark,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
		CreatedByID: row.CreatedByID,
		UpdatedByID: row.UpdatedByID,
		DeletedAt:   row.DeletedAt,
		Version:     row.Version,
	}
}

func (r *pointRepo) GetPointByID(ctx context.Context, id, orgID string) (*domain.Point, error) {
	db := r.getDB(ctx)
	row, err := r.q.GetPointByID(ctx, db, pgdb.GetPointByIDParams{ID: id, OrgID: orgID})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("POINT_NOT_FOUND", "point not found", nil)
	}
	result := rowToDomain(*row)
	return &result, nil
}

func (r *pointRepo) InsertPoint(ctx context.Context, p *domain.Point) (*domain.Point, error) {
	db := r.getDB(ctx)
	row, err := r.q.InsertPoint(ctx, db, pgdb.InsertPointParams{
		ID:          p.ID,
		OrgID:       p.OrgID,
		Name:        p.Name,
		Code:        p.Code,
		Latitude:    p.Latitude,
		Longitude:   p.Longitude,
		Address:     p.Address,
		Remark:      p.Remark,
		CreatedByID: p.CreatedByID,
		UpdatedByID: p.UpdatedByID,
	})
	if err != nil {
		if database.IsUniqueViolation(err) {
			return nil, errs.NewDuplicateError("POINT_CODE_ALREADY_EXISTS", "point code already exists in this org", nil)
		}
		return nil, err
	}
	result := rowToDomain(*row)
	return &result, nil
}

func (r *pointRepo) RetryUpdatePoint(ctx context.Context, id, orgID string, mutateFn func(*domain.Point) error) (*domain.Point, error) {
	var result *domain.Point
	err := transaction.WithTx(ctx, r.db, func(txCtx context.Context) error {
		p, err := r.GetPointByID(txCtx, id, orgID)
		if err != nil {
			return err
		}

		if err := mutateFn(p); err != nil {
			return err
		}

		txFromCtx := transaction.TxFromCtx(txCtx)

		updated, err := r.q.UpdatePoint(txCtx, txFromCtx, pgdb.UpdatePointParams{
			ID:          p.ID,
			OrgID:       p.OrgID,
			Name:        p.Name,
			Latitude:    p.Latitude,
			Longitude:   p.Longitude,
			Address:     p.Address,
			Remark:      p.Remark,
			UpdatedByID: p.UpdatedByID,
			DeletedAt:   p.DeletedAt,
			Version:     p.Version,
		})

		if err != nil {
			if errors.Is(err, database.ErrNoRows) {
				return errs.NewConflictError("POINT_UPDATE_CONFLICT", "point was updated by another transaction, please retry", nil)
			}
			if database.IsUniqueViolation(err) {
				return errs.NewDuplicateError("POINT_CODE_ALREADY_EXISTS", "point code already exists in this org", nil)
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
