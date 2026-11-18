package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/product/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

// SaveProductInput is the input DTO for upsert (sync from OMS via Kafka).
type SaveProductInput struct {
	ID             string
	OrgID          string
	Name           string
	Code           *string
	SKU            *string
	Barcode        *string
	ProductType    domain.ProductType
	StorageType    domain.StorageType
	UOM            *string
	Weight         *float64
	AdditionalUOMs *[]byte
	ComboItems     *[]byte
}

// SaveProduct upserts a product (called by the Kafka consumer in wms-6.1).
func (c *Command) SaveProduct(ctx context.Context, input SaveProductInput) (*domain.Product, error) {
	p := &domain.Product{
		ID:             input.ID,
		OrgID:          input.OrgID,
		Name:           input.Name,
		Code:           input.Code,
		SKU:            input.SKU,
		Barcode:        input.Barcode,
		ProductType:    input.ProductType,
		StorageType:    input.StorageType,
		UOM:            input.UOM,
		Weight:         input.Weight,
		AdditionalUOMs: input.AdditionalUOMs,
		ComboItems:     input.ComboItems,
	}
	return c.products.SaveProduct(ctx, p)
}

func (c *Command) CreateProductGroup(ctx context.Context, in domain.CreateProductGroupInput) (*domain.ProductGroupOutput, error) {
	actorID := cserver.UserIDFromCtx(ctx)
	code, err := c.counter.NextCode(ctx, in.OrgID, "PG")
	if err != nil {
		return nil, err
	}
	pg := domain.NewProductGroup(in.OrgID, in.Name, code, in.Remark, actorID)
	saved, err := c.pgRepo.InsertProductGroup(ctx, &pg)
	if err != nil {
		return nil, err
	}
	return domain.ToProductGroupOutput(saved), nil
}

func (c *Command) UpdateProductGroup(ctx context.Context, in domain.UpdateProductGroupInput) (*domain.ProductGroupOutput, error) {
	result, err := c.pgRepo.RetryUpdateProductGroup(ctx, in.ID, in.OrgID, func(pg *domain.ProductGroup) error {
		pg.Update(in)
		pg.MarkUpdated(cserver.UserIDFromCtx(ctx))
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToProductGroupOutput(result), nil
}

func (c *Command) DeleteProductGroup(ctx context.Context, in domain.DeleteProductGroupInput) error {
	_, err := c.pgRepo.RetryUpdateProductGroup(ctx, in.ID, in.OrgID, func(pg *domain.ProductGroup) error {
		pg.SoftDelete()
		pg.MarkUpdated(cserver.UserIDFromCtx(ctx))
		return nil
	})
	return err
}
