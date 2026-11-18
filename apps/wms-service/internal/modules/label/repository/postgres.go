package repository

import (
	"context"
	"errors"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/label/domain"
	labeldb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/label/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

type labelRepo struct {
	db database.Pool
	q  labeldb.Querier
}

func NewPostgres(db database.Pool) domain.LabelRepository {
	return &labelRepo{db: db, q: labeldb.New()}
}

func (r *labelRepo) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return r.db
}

func rowToDomain(row labeldb.Label) domain.Label {
	return domain.Label{
		ID:          row.ID,
		OrgID:       row.OrgID,
		Name:        row.Name,
		Code:        row.Code,
		Color:       row.Color,
		Remark:      row.Remark,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
		CreatedByID: row.CreatedByID,
		UpdatedByID: row.UpdatedByID,
		DeletedAt:   row.DeletedAt,
		Version:     row.Version,
	}
}

func (r *labelRepo) GetLabelByID(ctx context.Context, id, orgID string) (*domain.Label, error) {
	db := r.getDB(ctx)
	row, err := r.q.GetLabelByID(ctx, db, labeldb.GetLabelByIDParams{ID: id, OrgID: orgID})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("LABEL_NOT_FOUND", "label not found", nil)
	}
	result := rowToDomain(*row)
	return &result, nil
}

func (r *labelRepo) InsertLabel(ctx context.Context, l *domain.Label) (*domain.Label, error) {
	db := r.getDB(ctx)
	row, err := r.q.InsertLabel(ctx, db, labeldb.InsertLabelParams{
		ID:          l.ID,
		OrgID:       l.OrgID,
		Name:        l.Name,
		Code:        l.Code,
		Color:       l.Color,
		Remark:      l.Remark,
		CreatedByID: l.CreatedByID,
		UpdatedByID: l.UpdatedByID,
	})
	if err != nil {
		if database.IsUniqueViolation(err) {
			return nil, errs.NewDuplicateError("LABEL_ALREADY_EXISTS", "label already exists in this org", nil)
		}
		return nil, err
	}
	result := rowToDomain(*row)
	return &result, nil
}

func (r *labelRepo) RetryUpdateLabel(ctx context.Context, id, orgID string, mutateFn func(*domain.Label) error) (*domain.Label, error) {
	var result *domain.Label
	err := database.WithRetry(ctx, func() error {
		l, err := r.GetLabelByID(ctx, id, orgID)
		if err != nil {
			return err
		}

		if err := mutateFn(l); err != nil {
			return err
		}

		var updated *labeldb.Label
		if l.DeletedAt != nil {
			// soft delete path
			updated, err = r.q.DeleteLabel(ctx, r.getDB(ctx), labeldb.DeleteLabelParams{
				UpdatedAt:   l.UpdatedAt,
				DeletedAt:   l.DeletedAt,
				ID:          l.ID,
				OrgID:       l.OrgID,
				UpdatedByID: l.UpdatedByID,
				Version:     l.Version,
				NewVersion:  l.Version + 1,
			})
		} else {
			// update path
			updated, err = r.q.UpdateLabel(ctx, r.getDB(ctx), labeldb.UpdateLabelParams{
				UpdatedAt:   l.UpdatedAt,
				ID:          l.ID,
				OrgID:       l.OrgID,
				Name:        l.Name,
				Color:       l.Color,
				Remark:      l.Remark,
				UpdatedByID: l.UpdatedByID,
				Version:     l.Version,
				NewVersion:  l.Version + 1,
			})
		}

		if err != nil {
			// UPDATE/DELETE ... RETURNING yields no row when id+version don't match
			if errors.Is(err, database.ErrNoRows) {
				return errs.NewConcurrentUpdateError("LABEL_UPDATE_CONFLICT", "label was updated by another transaction, please retry", nil)
			}
			if database.IsUniqueViolation(err) {
				return errs.NewDuplicateError("LABEL_ALREADY_EXISTS", "label already exists in this org", nil)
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
