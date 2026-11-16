package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/product/domain"
	productdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/product/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func (q *Query) GetProduct(ctx context.Context, id, orgID string) (*domain.ProductOutput, error) {
	row, err := q.q.GetProductByID(ctx, q.getDB(ctx), productdb.GetProductByIDParams{
		ID:    id,
		OrgID: orgID,
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("PRODUCT_NOT_FOUND", "product not found", nil)
	}
	out := productRowToOutput(*row)
	return &out, nil
}

func (q *Query) ListProducts(ctx context.Context, in domain.ListProductsInput) ([]domain.ProductOutput, int32, error) {
	db := q.getDB(ctx)
	rows, err := q.q.ListProducts(ctx, db, productdb.ListProductsParams{
		OrgID:  in.OrgID,
		Search: in.Search,
		Lmt:    in.Limit,
		Off:    in.Offset,
	})
	if err != nil {
		return nil, 0, err
	}
	total, err := q.q.CountProducts(ctx, db, productdb.CountProductsParams{
		OrgID:  in.OrgID,
		Search: in.Search,
	})
	if err != nil {
		return nil, 0, err
	}
	out := make([]domain.ProductOutput, len(rows))
	for i, row := range rows {
		out[i] = productRowToOutput(row)
	}
	return out, int32(total), nil
}

// GetProductByDetail returns the most recent product whose SKU or barcode
// matches exactly; an empty SKU/barcode is ignored.
func (q *Query) GetProductByDetail(ctx context.Context, in domain.GetProductByDetailInput) (*domain.ProductOutput, error) {
	row, err := q.q.GetProductBySkuOrBarcode(ctx, q.getDB(ctx), productdb.GetProductBySkuOrBarcodeParams{
		OrgID:   in.OrgID,
		Sku:     val.PtrStr(in.SKU),
		Barcode: val.PtrStr(in.Barcode),
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("PRODUCT_NOT_FOUND", "product not found", nil)
	}
	out := productRowToOutput(*row)
	return &out, nil
}

func productRowToOutput(row productdb.Product) domain.ProductOutput {
	return domain.ProductOutput{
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
	}
}

func (q *Query) GetProductGroup(ctx context.Context, id, orgID string) (*domain.ProductGroupOutput, error) {
	row, err := q.q.GetProductGroupByID(ctx, q.getDB(ctx), productdb.GetProductGroupByIDParams{
		ID:    id,
		OrgID: orgID,
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("PRODUCT_GROUP_NOT_FOUND", "product group not found", nil)
	}
	return pgRowToOutput(*row), nil
}

func (q *Query) ListProductGroups(ctx context.Context, in domain.ListProductGroupsInput) ([]domain.ProductGroupOutput, int32, error) {
	db := q.getDB(ctx)

	total, err := q.q.CountProductGroups(ctx, db, productdb.CountProductGroupsParams{OrgID: in.OrgID})
	if err != nil {
		return nil, 0, err
	}

	rows, err := q.q.ListProductGroups(ctx, db, productdb.ListProductGroupsParams{
		OrgID: in.OrgID,
		Lmt:   in.Limit,
		Off:   in.Offset,
	})
	if err != nil {
		return nil, 0, err
	}

	out := make([]domain.ProductGroupOutput, len(rows))
	for i, row := range rows {
		out[i] = pgListRowToOutput(row)
	}
	return out, int32(total), nil
}

func pgRowToOutput(row productdb.ProductGroup) *domain.ProductGroupOutput {
	return &domain.ProductGroupOutput{
		ID:        row.ID,
		OrgID:     row.OrgID,
		Name:      row.Name,
		Code:      row.Code,
		Remark:    val.DerefStr(row.Remark),
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}

func pgListRowToOutput(row productdb.ProductGroup) domain.ProductGroupOutput {
	return domain.ProductGroupOutput{
		ID:        row.ID,
		OrgID:     row.OrgID,
		Name:      row.Name,
		Code:      row.Code,
		Remark:    val.DerefStr(row.Remark),
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}
