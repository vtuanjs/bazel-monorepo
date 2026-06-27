//go:generate mockgen -source=$GOFILE -destination=./mock/repository_product_group.go -package=mock
package domain

import "context"

type ProductGroupRepository interface {
	GetProductGroupByID(ctx context.Context, id, orgID string) (*ProductGroup, error)
	InsertProductGroup(ctx context.Context, pg *ProductGroup) (*ProductGroup, error)
	RetryUpdateProductGroup(ctx context.Context, id, orgID string, mutateFn func(*ProductGroup) error) (*ProductGroup, error)
}
