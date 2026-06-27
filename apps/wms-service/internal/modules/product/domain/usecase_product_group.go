//go:generate mockgen -source=$GOFILE -destination=./mock/usecase_product_group.go -package=mock
package domain

import "context"

type ProductGroupCommandPort interface {
	CreateProductGroup(ctx context.Context, in CreateProductGroupInput) (*ProductGroupOutput, error)
	UpdateProductGroup(ctx context.Context, in UpdateProductGroupInput) (*ProductGroupOutput, error)
	DeleteProductGroup(ctx context.Context, in DeleteProductGroupInput) error
}

type ProductGroupQueryPort interface {
	GetProductGroup(ctx context.Context, id, orgID string) (*ProductGroupOutput, error)
	ListProductGroups(ctx context.Context, in ListProductGroupsInput) ([]ProductGroupOutput, int32, error)
}
