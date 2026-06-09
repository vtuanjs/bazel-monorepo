//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type RoleRepository interface {
	GetByIDForWrite(ctx context.Context, id string) (*Role, error)
	Save(ctx context.Context, r *Role) (*Role, error)
	Delete(ctx context.Context, id string) error
}
