//go:generate mockgen -source=$GOFILE -destination=./mock/repository.go -package=mock
package domain

import "context"

type WarehouseZoneRepository interface {
	GetWarehouseZoneByID(ctx context.Context, id, orgID string) (*WarehouseZone, error)
	InsertWarehouseZone(ctx context.Context, wz *WarehouseZone) (*WarehouseZone, error)
	RetryUpdateWarehouseZone(ctx context.Context, id, orgID string, mutateFn func(*WarehouseZone) error) (*WarehouseZone, error)
}

type WarehouseLocationRepository interface {
	GetWarehouseLocationByID(ctx context.Context, id, orgID string) (*WarehouseLocation, error)
	InsertWarehouseLocation(ctx context.Context, wl *WarehouseLocation) (*WarehouseLocation, error)
	RetryUpdateWarehouseLocation(ctx context.Context, id, orgID string, mutateFn func(*WarehouseLocation) error) (*WarehouseLocation, error)
}
