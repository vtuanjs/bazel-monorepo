//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package usecase

import (
	"context"

	roledomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain"
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
)

// UserCommandPort defines all write operations for the user domain.
type UserCommandPort interface {
	// Create registers a new user after checking for duplicate email and hashing the password.
	// impl: internal/user/usecase/create_user.go
	Create(ctx context.Context, in domain.CreateInput) (*domain.UserOutput, error)

	// Update modifies a user's first/last name by ID.
	// impl: internal/user/usecase/update_user.go
	Update(ctx context.Context, id string, in domain.UpdateInput) (*domain.UserOutput, error)

	// Delete permanently removes a user by ID.
	// impl: internal/user/usecase/delete_user.go
	Delete(ctx context.Context, id string) error

	// AssignRole attaches a role to a user, validating role existence and preventing duplicates.
	// impl: internal/user/usecase/assign_role.go
	AssignRole(ctx context.Context, in domain.AssignRoleInput) (*domain.UserOutput, error)
}

// UserQueryPort defines all read operations for the user domain.
type UserQueryPort interface {
	// GetByID retrieves a single user by their ID.
	// impl: internal/user/usecase/get_user.go
	GetByID(ctx context.Context, id string) (*domain.UserOutput, error)

	// List returns a paginated list of users with optional status filter.
	// impl: internal/user/usecase/list_users.go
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
