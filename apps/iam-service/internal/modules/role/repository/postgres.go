package repository

import (
	"context"
	"errors"
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
	"github.com/vtuanjsorg/monorepo/libs/go/val"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain"
	roledb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/repository/db"
)

type roleRepo struct {
	db roledb.DBTX
	q  roledb.Querier
}

func NewPostgres(db roledb.DBTX) domain.RoleRepository {
	return &roleRepo{db: db, q: roledb.New()}
}

func (r *roleRepo) getDB(ctx context.Context) roledb.DBTX {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return r.db
}

func rowToDomain(id, name, group string, description, createdByID, updatedByID *string, createdAt time.Time, updatedAt *time.Time) domain.Role {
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
	}
}

func (r *roleRepo) GetByIDForWrite(ctx context.Context, id string) (*domain.Role, error) {
	db := r.getDB(ctx)
	row, err := r.q.GetRoleByIDForWrite(ctx, db, roledb.GetRoleByIDForWriteParams{ID: id})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ROLE_NOT_FOUND", "role not found", nil)
	}
	result := rowToDomain(row.ID, row.Name, row.Group, row.Description, row.CreatedByID, row.UpdatedByID, row.CreatedAt, row.UpdatedAt)
	return &result, nil
}

func (r *roleRepo) Save(ctx context.Context, ro *domain.Role) (*domain.Role, error) {
	db := r.getDB(ctx)
	row, err := r.q.SaveRole(ctx, db, roledb.SaveRoleParams{
		ID:          ro.ID,
		Name:        ro.Name,
		Group:       ro.Group,
		Description: val.PtrStr(ro.Description),
		CreatedByID: val.PtrStr(ro.CreatedByID),
		UpdatedByID: val.PtrStr(ro.UpdatedByID),
	})
	if err != nil {
		if errors.Is(err, database.ErrNoRows) {
			return nil, errs.NewNotFoundError("ROLE_NOT_FOUND", "role not found", nil)
		}
		if database.IsUniqueViolation(err) {
			return nil, errs.NewDuplicateError("ROLE_NAME_ALREADY_EXISTS", "role name already exists", nil)
		}
		return nil, err
	}
	result := rowToDomain(row.ID, row.Name, row.Group, row.Description, row.CreatedByID, row.UpdatedByID, row.CreatedAt, row.UpdatedAt)
	return &result, nil
}

func (r *roleRepo) Delete(ctx context.Context, id string) error {
	db := r.getDB(ctx)
	return r.q.DeleteRole(ctx, db, roledb.DeleteRoleParams{ID: id})
}
