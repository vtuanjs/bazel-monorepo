//go:generate mockgen -source=$GOFILE -destination=./mock/usecase.go -package=mock
package domain

import "context"

type WarehouseZoneCommandPort interface {
	CreateWarehouseZone(ctx context.Context, in CreateWarehouseZoneInput) (*WarehouseZoneOutput, error)
	UpdateWarehouseZone(ctx context.Context, in UpdateWarehouseZoneInput) (*WarehouseZoneOutput, error)
	DeleteWarehouseZone(ctx context.Context, in DeleteWarehouseZoneInput) error
}

type WarehouseZoneQueryPort interface {
	GetWarehouseZone(ctx context.Context, id, orgID string) (*WarehouseZoneOutput, error)
	ListWarehouseZones(ctx context.Context, in ListWarehouseZonesInput) ([]WarehouseZoneOutput, int32, error)
}

type WarehouseLocationCommandPort interface {
	CreateWarehouseLocation(ctx context.Context, in CreateWarehouseLocationInput) (*WarehouseLocationOutput, error)
	UpdateWarehouseLocation(ctx context.Context, in UpdateWarehouseLocationInput) (*WarehouseLocationOutput, error)
	DeleteWarehouseLocation(ctx context.Context, in DeleteWarehouseLocationInput) error
}

type WarehouseLocationQueryPort interface {
	GetWarehouseLocation(ctx context.Context, id, orgID string) (*WarehouseLocationOutput, error)
	ListWarehouseLocations(ctx context.Context, in ListWarehouseLocationsInput) ([]WarehouseLocationOutput, int32, error)
}
