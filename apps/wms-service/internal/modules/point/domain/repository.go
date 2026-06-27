//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type PointRepository interface {
	GetPointByID(ctx context.Context, id, orgID string) (*Point, error)
	InsertPoint(ctx context.Context, p *Point) (*Point, error)
	RetryUpdatePoint(ctx context.Context, id, orgID string, mutateFn func(*Point) error) (*Point, error)
}
