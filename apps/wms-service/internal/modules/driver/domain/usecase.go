//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type DriverCommandPort interface {
	CreateDriver(ctx context.Context, in CreateDriverInput) (*DriverOutput, error)
	UpdateDriver(ctx context.Context, in UpdateDriverInput) (*DriverOutput, error)
	DeleteDriver(ctx context.Context, in DeleteDriverInput) error
	MobileUpdateDriver(ctx context.Context, in MobileUpdateDriverInput) (*DriverOutput, error)
}

type DriverQueryPort interface {
	GetDriver(ctx context.Context, id, orgID string) (*DriverOutput, error)
	// MobileGetDriver returns the record bound to the calling user; there is no
	// id parameter, so a driver can only ever read their own personal data.
	MobileGetDriver(ctx context.Context, orgID string) (*DriverOutput, error)
	ListDrivers(ctx context.Context, in ListDriversInput) ([]DriverOutput, int32, error)
	ExportDrivers(ctx context.Context, in ExportDriversInput) ([][]string, error)
}
