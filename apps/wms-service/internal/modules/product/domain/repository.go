//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

// ProductRepository is the write-path interface for the product aggregate.
// Read queries go directly from transport to the sqlc Querier.
type ProductRepository interface {
	SaveProduct(ctx context.Context, p *Product) (*Product, error)
	GetProductByID(ctx context.Context, id, orgID string) (*Product, error)
}
