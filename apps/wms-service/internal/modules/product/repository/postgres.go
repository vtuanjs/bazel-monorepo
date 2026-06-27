package repository

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/product/domain"
	productdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/product/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

type productRepo struct {
	db database.Pool
	q  productdb.Querier
}

// NewPostgres constructs a ProductRepository backed by Postgres.
func NewPostgres(db database.Pool) domain.ProductRepository {
	return &productRepo{db: db, q: productdb.New()}
}

func (r *productRepo) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return r.db
}

func rowToDomain(row *productdb.Product) domain.Product {
	return domain.Product{
		ID:             row.ID,
		OrgID:          row.OrgID,
		Name:           row.Name,
		Code:           row.Code,
		SKU:            row.Sku,
		Barcode:        row.Barcode,
		ProductType:    domain.ProductType(row.ProductType),
		StorageType:    domain.StorageType(row.StorageType),
		UOM:            row.Uom,
		Weight:         row.Weight,
		AdditionalUOMs: row.AdditionalUoms,
		ComboItems:     row.ComboItems,
		CreatedAt:      row.CreatedAt,
		UpdatedAt:      row.UpdatedAt,
		CreatedByID:    row.CreatedByID,
		UpdatedByID:    row.UpdatedByID,
		DeletedAt:      row.DeletedAt,
		Version:        row.Version,
	}
}

func (r *productRepo) SaveProduct(ctx context.Context, p *domain.Product) (*domain.Product, error) {
	db := r.getDB(ctx)
	row, err := r.q.SaveProduct(ctx, db, productdb.SaveProductParams{
		ID:             p.ID,
		OrgID:          p.OrgID,
		Name:           p.Name,
		Code:           p.Code,
		Sku:            p.SKU,
		Barcode:        p.Barcode,
		ProductType:    productdb.ProductType(p.ProductType),
		StorageType:    productdb.StorageType(p.StorageType),
		Uom:            p.UOM,
		Weight:         p.Weight,
		AdditionalUoms: p.AdditionalUOMs,
		ComboItems:     p.ComboItems,
		CreatedByID:    p.CreatedByID,
		UpdatedByID:    p.UpdatedByID,
	})
	if err != nil {
		return nil, err
	}
	result := rowToDomain(row)
	return &result, nil
}

func (r *productRepo) GetProductByID(ctx context.Context, id, orgID string) (*domain.Product, error) {
	db := r.getDB(ctx)
	row, err := r.q.GetProductByID(ctx, db, productdb.GetProductByIDParams{
		ID:    id,
		OrgID: orgID,
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("PRODUCT_NOT_FOUND", "product not found", nil)
	}
	result := rowToDomain(row)
	return &result, nil
}
