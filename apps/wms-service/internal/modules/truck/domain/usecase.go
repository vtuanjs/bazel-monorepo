//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type TruckCommandPort interface {
	CreateTruck(ctx context.Context, in CreateTruckInput) (*TruckOutput, error)
	UpdateTruck(ctx context.Context, in UpdateTruckInput) (*TruckOutput, error)
	DeleteTruck(ctx context.Context, in DeleteTruckInput) error
}

type TruckQueryPort interface {
	GetTruck(ctx context.Context, id, orgID string) (*TruckOutput, error)
	ListTrucks(ctx context.Context, in ListTrucksInput) ([]TruckOutput, int32, error)
	AllTrucks(ctx context.Context, in AllTrucksInput) ([]TruckOutput, error)
	GetTrucksByCodes(ctx context.Context, orgID string, codes []string) ([]TruckOutput, error)
}
