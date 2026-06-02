//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain"
)

type RoleCommandPort interface {
	Create(ctx context.Context, in domain.CreateInput) (*domain.RoleOutput, error)
	Delete(ctx context.Context, id string) error
}

type RoleQueryPort interface {
	GetByID(ctx context.Context, id string) (*domain.RoleOutput, error)
	List(ctx context.Context) ([]*domain.RoleOutput, error)
}

type Command struct{ Roles domain.Repository }

func NewCommand(roles domain.Repository) *Command { return &Command{Roles: roles} }

type Query struct{ Roles domain.Repository }

func NewQuery(roles domain.Repository) *Query { return &Query{Roles: roles} }
