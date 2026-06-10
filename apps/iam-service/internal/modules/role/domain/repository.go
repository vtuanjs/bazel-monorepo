//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type RoleRepository interface {
	GetRoleByIDForCmd(ctx context.Context, id string) (*Role, error)
	SaveRole(ctx context.Context, r *Role) (*Role, error)
}
