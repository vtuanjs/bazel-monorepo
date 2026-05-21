//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type Repository interface {
	// Save persists a new user record.
	// impl: internal/user/repository/postgres.go
	Save(ctx context.Context, u *User) error

	// Update modifies an existing user record.
	// impl: internal/user/repository/postgres.go
	Update(ctx context.Context, u *User) error

	// Delete permanently removes a user by ID.
	// impl: internal/user/repository/postgres.go
	Delete(ctx context.Context, id string) error

	// FindByID retrieves a user by their ID.
	// impl: internal/user/repository/postgres.go
	FindByID(ctx context.Context, id string) (*User, error)

	// FindByEmail retrieves a user by their email address.
	// impl: internal/user/repository/postgres.go
	FindByEmail(ctx context.Context, email string) (*User, error)

	// ExistsByEmail reports whether a user with the given email exists.
	// impl: internal/user/repository/postgres.go
	ExistsByEmail(ctx context.Context, email string) (bool, error)

	// List returns a paginated list of users matching the given params.
	// impl: internal/user/repository/postgres.go
	List(ctx context.Context, params ListParams) ([]*User, int64, error)

	// FindAuthUserByEmail retrieves auth credentials for a user by email.
	// impl: internal/user/repository/postgres.go
	FindAuthUserByEmail(ctx context.Context, email string) (*UserAuth, error)

	// FindAuthUserByID retrieves auth credentials for a user by ID.
	// impl: internal/user/repository/postgres.go
	FindAuthUserByID(ctx context.Context, id string) (*UserAuth, error)

	// UserExistsByID reports whether a user with the given ID exists.
	// impl: internal/user/repository/postgres.go
	UserExistsByID(ctx context.Context, id string) (bool, error)

	// FindUserIDByEmail returns the user ID associated with the given email.
	// impl: internal/user/repository/postgres.go
	FindUserIDByEmail(ctx context.Context, email string) (string, error)
}
