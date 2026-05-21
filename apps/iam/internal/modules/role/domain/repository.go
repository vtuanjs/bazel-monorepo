//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type Repository interface {
	// Save persists a new role record.
	// impl: internal/role/repository/postgres.go
	Save(ctx context.Context, r *Role) error

	// Update modifies an existing role record.
	// impl: internal/role/repository/postgres.go
	Update(ctx context.Context, r *Role) error

	// Delete permanently removes a role by ID.
	// impl: internal/role/repository/postgres.go
	Delete(ctx context.Context, id string) error

	// FindByID retrieves a role by its ID.
	// impl: internal/role/repository/postgres.go
	FindByID(ctx context.Context, id string) (*Role, error)

	// FindByName retrieves a role by its name.
	// impl: internal/role/repository/postgres.go
	FindByName(ctx context.Context, name string) (*Role, error)

	// FindByIDs retrieves multiple roles by their IDs.
	// impl: internal/role/repository/postgres.go
	FindByIDs(ctx context.Context, ids []string) ([]*Role, error)

	// List returns all roles.
	// impl: internal/role/repository/postgres.go
	List(ctx context.Context) ([]*Role, error)

	// RoleExistsByID reports whether a role with the given ID exists.
	// impl: internal/role/repository/postgres.go
	RoleExistsByID(ctx context.Context, id string) (bool, error)
}
