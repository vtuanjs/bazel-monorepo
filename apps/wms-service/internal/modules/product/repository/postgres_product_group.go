package repository

import (
	"context"
	"errors"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/product/domain"
	productdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/product/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

type productGroupRepo struct {
	db database.Pool
	q  productdb.Querier
}

func NewProductGroupPostgres(db database.Pool) domain.ProductGroupRepository {
	return &productGroupRepo{db: db, q: productdb.New()}
}

func (r *productGroupRepo) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return r.db
}

func pgRowToDomain(row productdb.ProductGroup) domain.ProductGroup {
	return domain.ProductGroup{
		ID:          row.ID,
		OrgID:       row.OrgID,
		Name:        row.Name,
		Code:        row.Code,
		Remark:      row.Remark,
		CreatedByID: val.DerefStr(row.CreatedByID),
		UpdatedByID: val.DerefStr(row.UpdatedByID),
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
		DeletedAt:   row.DeletedAt,
		Version:     row.Version,
	}
}

func (r *productGroupRepo) GetProductGroupByID(ctx context.Context, id, orgID string) (*domain.ProductGroup, error) {
	row, err := r.q.GetProductGroupByID(ctx, r.getDB(ctx), productdb.GetProductGroupByIDParams{ID: id, OrgID: orgID})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("PRODUCT_GROUP_NOT_FOUND", "product group not found", nil)
	}
	result := pgRowToDomain(*row)
	return &result, nil
}

func (r *productGroupRepo) InsertProductGroup(ctx context.Context, pg *domain.ProductGroup) (*domain.ProductGroup, error) {
	row, err := r.q.InsertProductGroup(ctx, r.getDB(ctx), productdb.InsertProductGroupParams{
		ID:          pg.ID,
		OrgID:       pg.OrgID,
		Name:        pg.Name,
		Code:        pg.Code,
		Remark:      pg.Remark,
		CreatedByID: val.PtrStr(pg.CreatedByID),
		UpdatedByID: val.PtrStr(pg.UpdatedByID),
	})
	if err != nil {
		if database.IsUniqueViolation(err) {
			return nil, errs.NewDuplicateError("PRODUCT_GROUP_CODE_ALREADY_EXISTS", "product group code already exists in this org", nil)
		}
		return nil, err
	}
	result := pgRowToDomain(*row)
	return &result, nil
}

func (r *productGroupRepo) RetryUpdateProductGroup(ctx context.Context, id, orgID string, mutateFn func(*domain.ProductGroup) error) (*domain.ProductGroup, error) {
	var result *domain.ProductGroup
	err := database.WithRetry(ctx, func() error {
		pg, err := r.GetProductGroupByID(ctx, id, orgID)
		if err != nil {
			return err
		}
		if err := mutateFn(pg); err != nil {
			return err
		}

		db := r.getDB(ctx)
		var updated *productdb.ProductGroup
		if pg.DeletedAt != nil {
			updated, err = r.q.DeleteProductGroup(ctx, db, productdb.DeleteProductGroupParams{
				UpdatedAt:   pg.UpdatedAt,
				DeletedAt:   pg.DeletedAt,
				ID:          pg.ID,
				OrgID:       pg.OrgID,
				UpdatedByID: val.PtrStr(pg.UpdatedByID),
				Version:     pg.Version,
				NewVersion:  pg.Version + 1,
			})
		} else {
			updated, err = r.q.UpdateProductGroup(ctx, db, productdb.UpdateProductGroupParams{
				UpdatedAt:   pg.UpdatedAt,
				ID:          pg.ID,
				OrgID:       pg.OrgID,
				Name:        pg.Name,
				Remark:      pg.Remark,
				UpdatedByID: val.PtrStr(pg.UpdatedByID),
				Version:     pg.Version,
				NewVersion:  pg.Version + 1,
			})
		}
		if err != nil {
			if errors.Is(err, database.ErrNoRows) {
				return errs.NewConcurrentUpdateError("PRODUCT_GROUP_UPDATE_CONFLICT", "product group was updated by another transaction, please retry", nil)
			}
			if database.IsUniqueViolation(err) {
				return errs.NewDuplicateError("PRODUCT_GROUP_CODE_ALREADY_EXISTS", "product group code already exists in this org", nil)
			}
			return err
		}
		mapped := pgRowToDomain(*updated)
		result = &mapped
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
