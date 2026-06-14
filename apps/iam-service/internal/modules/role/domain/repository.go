//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type RoleRepository interface {
	GetRoleByID(ctx context.Context, id string) (*Role, error)
	InsertRole(ctx context.Context, r *Role) (*Role, error)
	RetryUpdateRole(ctx context.Context, id string, mutateFn func(*Role) error) (*Role, error)
}
