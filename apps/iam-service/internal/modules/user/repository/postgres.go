package repository

import (
	"context"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	userdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/repository/db"
)

type userRepo struct{ q userdb.Querier }

// NewPostgres returns a concrete *userRepo that satisfies:
// - domain.Repository (for user application)
func NewPostgres(q userdb.Querier) *userRepo {
	return &userRepo{q}
}

func userToDomain(row *userdb.User) *domain.User {
	return &domain.User{
		ID:        row.ID,
		Email:     row.Email,
		Password:  row.Password,
		FirstName: row.FirstName,
		LastName:  row.LastName,
		Status:    domain.Status(row.Status),
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}

func (r *userRepo) Save(ctx context.Context, u *domain.User) error {
	return r.q.InsertUser(ctx, userdb.InsertUserParams{
		ID:        u.ID,
		Email:     u.Email,
		Password:  u.Password,
		FirstName: u.FirstName,
		LastName:  u.LastName,
		Status:    string(u.Status),
	})
}

func (r *userRepo) FindByID(ctx context.Context, id string) (*domain.User, error) {
	row, err := r.q.GetUserByID(ctx, userdb.GetUserByIDParams{ID: id})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, domain.ErrNotFound
	}
	return userToDomain(row), nil
}

func (r *userRepo) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	row, err := r.q.GetUserByEmail(ctx, userdb.GetUserByEmailParams{Email: email})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, domain.ErrNotFound
	}
	return userToDomain(row), nil
}

func (r *userRepo) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	row, err := r.q.GetUserByEmail(ctx, userdb.GetUserByEmailParams{Email: email})
	if err != nil {
		return false, err
	}
	return row != nil, nil
}

func (r *userRepo) Update(ctx context.Context, u *domain.User) error {
	return r.q.UpdateUser(ctx, userdb.UpdateUserParams{
		ID:        u.ID,
		FirstName: u.FirstName,
		LastName:  u.LastName,
		Status:    string(u.Status),
		UpdatedAt: u.UpdatedAt,
	})
}

func (r *userRepo) Delete(ctx context.Context, id string) error {
	return r.q.DeleteUser(ctx, userdb.DeleteUserParams{ID: id})
}

func (r *userRepo) List(ctx context.Context, params domain.ListParams) ([]*domain.User, int64, error) {
	var status *string
	if params.Status != nil {
		s := string(*params.Status)
		status = &s
	}
	rows, err := r.q.ListUsers(ctx, userdb.ListUsersParams{
		Status: status,
		Off:    int32((params.Page - 1) * params.Limit),
		Lmt:    int32(params.Limit),
	})
	if err != nil {
		return nil, 0, err
	}
	var statusStr string
	if status != nil {
		statusStr = *status
	}
	total, err := r.q.CountUsers(ctx, userdb.CountUsersParams{Status: statusStr})
	if err != nil {
		return nil, 0, err
	}
	users := make([]*domain.User, len(rows))
	for i, row := range rows {
		users[i] = userToDomain(row)
	}
	return users, total, nil
}

func (r *userRepo) FindAuthUserByEmail(ctx context.Context, email string) (*domain.UserAuth, error) {
	u, err := r.FindByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	return &domain.UserAuth{
		ID:        u.ID,
		Password:  u.Password,
		IsActive:  u.IsActive(),
		RoleNames: u.RoleNames(),
	}, nil
}

func (r *userRepo) FindAuthUserByID(ctx context.Context, id string) (*domain.UserAuth, error) {
	u, err := r.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &domain.UserAuth{
		ID:        u.ID,
		Password:  u.Password,
		IsActive:  u.IsActive(),
		RoleNames: u.RoleNames(),
	}, nil
}

func (r *userRepo) UserExistsByID(ctx context.Context, id string) (bool, error) {
	_, err := r.FindByID(ctx, id)
	if err != nil {
		if errs.IsNotFoundError(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (r *userRepo) FindUserIDByEmail(ctx context.Context, email string) (string, error) {
	u, err := r.FindByEmail(ctx, email)
	if err != nil {
		return "", err
	}
	return u.ID, nil
}
