//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type RoleCommandPort interface {
	Create(ctx context.Context, in CreateInput) (*RoleOutput, error)
	Update(ctx context.Context, in UpdateInput) (*RoleOutput, error)
	Delete(ctx context.Context, id string) error
}

type RoleQueryPort interface {
	GetByID(ctx context.Context, id string) (*RoleOutput, error)
	List(ctx context.Context) ([]*RoleOutput, error)
}
