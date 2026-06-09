package repository

import (
	"context"
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain"
	roledb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/repository/db"
)

type roleRepo struct{ q roledb.Querier }

// NewPostgres returns a concrete *roleRepo that satisfies domain.Repository,
// user/domain.RoleChecker, and org/domain.RoleChecker via duck typing.
func NewPostgres(q roledb.Querier) *roleRepo {
	return &roleRepo{q}
}

func ptrString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func derefTime(t *time.Time) time.Time {
	if t == nil {
		return time.Time{}
	}
	return *t
}

func roleByIDToDomain(row *roledb.GetRoleByIDRow) *domain.Role {
	return &domain.Role{
		ID:          row.ID,
		Name:        row.Name,
		Group:       row.Group,
		Description: derefString(row.Description),
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   derefTime(row.UpdatedAt),
	}
}

func roleByNameToDomain(row *roledb.GetRoleByNameRow) *domain.Role {
	return &domain.Role{
		ID:          row.ID,
		Name:        row.Name,
		Group:       row.Group,
		Description: derefString(row.Description),
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   derefTime(row.UpdatedAt),
	}
}

func listRoleToDomain(row *roledb.ListRolesRow) *domain.Role {
	return &domain.Role{
		ID:          row.ID,
		Name:        row.Name,
		Group:       row.Group,
		Description: derefString(row.Description),
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   derefTime(row.UpdatedAt),
	}
}

func (r *roleRepo) Save(ctx context.Context, ro *domain.Role) error {
	err := r.q.InsertRole(ctx, roledb.InsertRoleParams{
		ID:          ro.ID,
		Name:        ro.Name,
		Group:       ro.Group,
		Description: ptrString(ro.Description),
	})
	if err != nil {
		if database.IsUniqueViolation(err) {
			return errs.NewDuplicateError("role.name_already_exists", "role name already exists", nil)
		}
		return err
	}
	return nil
}

func (r *roleRepo) FindByID(ctx context.Context, id string) (*domain.Role, error) {
	row, err := r.q.GetRoleByID(ctx, roledb.GetRoleByIDParams{ID: id})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("role.not_found", "role not found", nil)
	}
	return roleByIDToDomain(row), nil
}

func (r *roleRepo) FindByName(ctx context.Context, name string) (*domain.Role, error) {
	row, err := r.q.GetRoleByName(ctx, roledb.GetRoleByNameParams{Name: name})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("role.not_found", "role not found", nil)
	}
	return roleByNameToDomain(row), nil
}

func (r *roleRepo) FindByIDs(ctx context.Context, ids []string) ([]*domain.Role, error) {
	roles := make([]*domain.Role, 0, len(ids))
	for _, id := range ids {
		ro, err := r.FindByID(ctx, id)
		if err != nil {
			continue
		}
		roles = append(roles, ro)
	}
	return roles, nil
}

func (r *roleRepo) List(ctx context.Context) ([]*domain.Role, error) {
	rows, err := r.q.ListRoles(ctx)
	if err != nil {
		return nil, err
	}
	roles := make([]*domain.Role, len(rows))
	for i, row := range rows {
		roles[i] = listRoleToDomain(row)
	}
	return roles, nil
}

func (r *roleRepo) Update(ctx context.Context, ro *domain.Role) error {
	return r.q.UpdateRole(ctx, roledb.UpdateRoleParams{
		ID:          ro.ID,
		Name:        ro.Name,
		Description: ptrString(ro.Description),
	})
}

func (r *roleRepo) Delete(ctx context.Context, id string) error {
	return r.q.DeleteRole(ctx, roledb.DeleteRoleParams{ID: id})
}

func (r *roleRepo) RoleExistsByID(ctx context.Context, id string) (bool, error) {
	_, err := r.FindByID(ctx, id)
	if err != nil {
		if errs.IsNotFoundError(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}
