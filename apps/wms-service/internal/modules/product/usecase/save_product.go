package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/product/domain"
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
func (c *command) SaveProduct(ctx context.Context, input SaveProductInput) (*domain.Product, error) {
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
