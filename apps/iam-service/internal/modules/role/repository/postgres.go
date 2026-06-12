package repository

import (
	"context"
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
	"github.com/vtuanjsorg/monorepo/libs/go/val"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain"
	roledb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/repository/db"
)

type roleRepo struct {
	db database.DB
	q  roledb.Querier
}

func NewPostgres(db database.DB) domain.RoleRepository {
	return &roleRepo{db: db, q: roledb.New()}
}

func (r *roleRepo) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return r.db
}

func rowToDomain(id, name, group string, description, createdByID, updatedByID *string, createdAt time.Time, updatedAt, deletedAt *time.Time) domain.Role {
	var ua time.Time
	if updatedAt != nil {
		ua = *updatedAt
	}
	return domain.Role{
		ID:          id,
		Name:        name,
		Group:       group,
		Description: val.DerefStr(description, ""),
		CreatedByID: val.DerefStr(createdByID, ""),
		UpdatedByID: val.DerefStr(updatedByID, ""),
		CreatedAt:   createdAt,
		UpdatedAt:   ua,
		DeletedAt:   deletedAt,
	}
}

func (r *roleRepo) GetRoleByIDForCmd(ctx context.Context, id string) (*domain.Role, error) {
	db := r.getDB(ctx)
	row, err := r.q.GetRoleByIDForCmd(ctx, db, roledb.GetRoleByIDForCmdParams{ID: id})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ROLE_NOT_FOUND", "role not found", nil)
	}
	result := rowToDomain(row.ID, row.Name, row.Group, row.Description, row.CreatedByID, row.UpdatedByID, row.CreatedAt, row.UpdatedAt, row.DeletedAt)
	return &result, nil
}

func (r *roleRepo) SaveRole(ctx context.Context, ro *domain.Role) (*domain.Role, error) {
	db := r.getDB(ctx)
	row, err := r.q.SaveRole(ctx, db, roledb.SaveRoleParams{
		ID:          ro.ID,
		Name:        ro.Name,
		Group:       ro.Group,
		Description: val.PtrStr(ro.Description),
		CreatedByID: val.PtrStr(ro.CreatedByID),
		UpdatedByID: val.PtrStr(ro.UpdatedByID),
		DeletedAt:   ro.DeletedAt,
	})
	if err != nil {
		if database.IsUniqueViolation(err) {
			return nil, errs.NewDuplicateError("ROLE_NAME_ALREADY_EXISTS", "role name already exists", nil)
		}
		return nil, err
	}
	result := rowToDomain(row.ID, row.Name, row.Group, row.Description, row.CreatedByID, row.UpdatedByID, row.CreatedAt, row.UpdatedAt, row.DeletedAt)
	return &result, nil
}
