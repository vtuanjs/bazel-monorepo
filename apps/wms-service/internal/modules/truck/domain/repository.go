//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type TruckRepository interface {
	GetTruckByID(ctx context.Context, id, orgID string) (*Truck, error)
	InsertTruck(ctx context.Context, t *Truck) (*Truck, error)
	RetryUpdateTruck(ctx context.Context, id, orgID string, mutateFn func(*Truck) error) (*Truck, error)
}
