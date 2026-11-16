package domain

import "time"

// ProductType mirrors the DB enum product_type.
type ProductType string

const (
	ProductTypeMaterial ProductType = "MATERIAL"
	ProductTypeProduct  ProductType = "PRODUCT"
	ProductTypeCombo    ProductType = "COMBO"
)

// StorageType mirrors the DB enum storage_type.
type StorageType string

const (
	StorageTypeNormal StorageType = "NORMAL"
	StorageTypeCold   StorageType = "COLD"
	StorageTypeFrozen StorageType = "FROZEN"
)

// Product is the domain aggregate for a product synced from OMS.
type Product struct {
	ID             string
	OrgID          string
	Name           string
	Code           *string
	SKU            *string
	Barcode        *string
	ProductType    ProductType
	StorageType    StorageType
	UOM            *string
	Weight         *float64
	AdditionalUOMs *[]byte
	ComboItems     *[]byte
	CreatedAt      time.Time
	UpdatedAt      time.Time
	CreatedByID    *string
	UpdatedByID    *string
	DeletedAt      *time.Time
	Version        int32
}

// ListProductsInput is the paginated product list filter.
type ListProductsInput struct {
	OrgID  string
	Search *string
	Limit  int32
	Offset int32
}

// GetProductByDetailInput looks a product up by exact SKU or barcode.
type GetProductByDetailInput struct {
	OrgID   string
	SKU     string
	Barcode string
}

// ProductOutput is the read model returned by the product queries.
type ProductOutput struct {
	ID             string
	OrgID          string
	Name           string
	Code           *string
	SKU            *string
	Barcode        *string
	ProductType    ProductType
	StorageType    StorageType
	UOM            *string
	Weight         *float64
	AdditionalUOMs *[]byte
	ComboItems     *[]byte
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
