//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain"
)

// RoleCommandPort defines all write operations for the role domain.
type RoleCommandPort interface {
	// Create registers a new role after checking for duplicate name.
	// impl: internal/role/usecase/create_role.go
	Create(ctx context.Context, in domain.CreateInput) (*domain.RoleOutput, error)

	// Delete permanently removes a role by ID.
	// impl: internal/role/usecase/delete_role.go
	Delete(ctx context.Context, id string) error
}

// RoleQueryPort defines all read operations for the role domain.
type RoleQueryPort interface {
	// GetByID retrieves a single role by its ID.
	// impl: internal/role/usecase/get_role.go
	GetByID(ctx context.Context, id string) (*domain.RoleOutput, error)

	// List returns all roles.
	// impl: internal/role/usecase/list_roles.go
	List(ctx context.Context) ([]*domain.RoleOutput, error)
}

type Command struct{ Roles domain.Repository }

func NewCommand(roles domain.Repository) *Command { return &Command{Roles: roles} }

type Query struct{ Roles domain.Repository }

func NewQuery(roles domain.Repository) *Query { return &Query{Roles: roles} }
