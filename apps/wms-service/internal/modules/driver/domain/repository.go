//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type DriverRepository interface {
	GetDriverByID(ctx context.Context, id, orgID string) (*Driver, error)
	// GetDriverByUserID loads the driver bound to an IAM user. The Mobile*
	// write path needs it because the caller identifies itself by token, not
	// by id.
	GetDriverByUserID(ctx context.Context, userID, orgID string) (*Driver, error)
	InsertDriver(ctx context.Context, d *Driver) (*Driver, error)
	RetryUpdateDriver(ctx context.Context, id, orgID string, mutateFn func(*Driver) error) (*Driver, error)
}
