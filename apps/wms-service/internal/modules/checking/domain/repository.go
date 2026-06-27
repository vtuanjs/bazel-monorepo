//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type CheckingRepository interface {
	GetCheckingByID(ctx context.Context, id, orgID string) (*Checking, error)
	InsertChecking(ctx context.Context, c *Checking) (*Checking, error)
	RetryUpdateChecking(ctx context.Context, id, orgID string, mutateFn func(*Checking) error) (*Checking, error)
}
