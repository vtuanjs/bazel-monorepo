//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type PointCommandPort interface {
	CreatePoint(ctx context.Context, in CreatePointInput) (*PointOutput, error)
	UpdatePoint(ctx context.Context, in UpdatePointInput) (*PointOutput, error)
	DeletePoint(ctx context.Context, in DeletePointInput) error
}

type PointQueryPort interface {
	GetPoint(ctx context.Context, id, orgID string) (*PointOutput, error)
	ListPoints(ctx context.Context, in ListPointsInput) ([]PointOutput, int32, error)
}
