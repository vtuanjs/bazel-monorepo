//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

// UnitLoadRepository is the write-path interface for unit load persistence.
// Implementations live in repository/postgres.go.
type UnitLoadRepository interface {
	GetUnitLoadByID(ctx context.Context, id string) (*UnitLoad, error)
	InsertUnitLoad(ctx context.Context, ul *UnitLoad) (*UnitLoad, error)
	RetryUpdateUnitLoad(ctx context.Context, id string, mutateFn func(*UnitLoad) error) (*UnitLoad, error)
}
