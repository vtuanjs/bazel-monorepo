//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type CheckingCommandPort interface {
	CreateChecking(ctx context.Context, in CreateCheckingInput) (*CheckingOutput, error)
	RegisterDriver(ctx context.Context, in RegisterDriverInput) (*CheckingOutput, error)
	UpdateChecking(ctx context.Context, in UpdateCheckingInput) (*CheckingOutput, error)
	DeleteChecking(ctx context.Context, in DeleteCheckingInput) error
}

type CheckingQueryPort interface {
	GetChecking(ctx context.Context, id, orgID string) (*CheckingOutput, error)
	ListCheckings(ctx context.Context, in ListCheckingsInput) ([]CheckingOutput, int32, error)
}
