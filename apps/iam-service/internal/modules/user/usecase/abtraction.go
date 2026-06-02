//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package usecase

import (
	"context"

	roledomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain"
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
)

type UserCommandPort interface {
	Create(ctx context.Context, in domain.CreateInput) (*domain.UserOutput, error)
	Update(ctx context.Context, id string, in domain.UpdateInput) (*domain.UserOutput, error)
	Delete(ctx context.Context, id string) error
	AssignRole(ctx context.Context, in domain.AssignRoleInput) (*domain.UserOutput, error)
}

type UserQueryPort interface {
	GetByID(ctx context.Context, id string) (*domain.UserOutput, error)
	List(ctx context.Context, in domain.ListInput) ([]*domain.UserOutput, int64, error)
}

type Command struct {
	Users domain.Repository
	Roles roledomain.Repository
}

func NewCommand(users domain.Repository, roles roledomain.Repository) *Command {
	return &Command{Users: users, Roles: roles}
}

type Query struct {
	Users domain.Repository
}

func NewQuery(users domain.Repository) *Query {
	return &Query{Users: users}
}
