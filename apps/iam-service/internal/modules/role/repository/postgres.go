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
	db database.Pool
	q  roledb.Querier
}

func NewPostgres(db database.Pool) domain.RoleRepository {
	return &roleRepo{db: db, q: roledb.New()}
}

func (r *roleRepo) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return r.db
}

func rowToDomain(id, name string, appID *string, description, createdByID, updatedByID *string, createdAt time.Time, updatedAt, deletedAt *time.Time, version int32) domain.Role {
	var ua time.Time
	if updatedAt != nil {
		ua = *updatedAt
	}
	return domain.Role{
		ID:          id,
		Name:        name,
		AppID:       val.DerefStr(appID),
		Description: val.DerefStr(description),
		CreatedByID: val.DerefStr(createdByID),
		UpdatedByID: val.DerefStr(updatedByID),
		CreatedAt:   createdAt,
		UpdatedAt:   ua,
		DeletedAt:   deletedAt,
		Version:     version,
	}
}

func (r *roleRepo) GetRoleByID(ctx context.Context, id string) (*domain.Role, error) {
	db := r.getDB(ctx)
	row, err := r.q.GetRoleByID(ctx, db, roledb.GetRoleByIDParams{ID: id})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ROLE_NOT_FOUND", "role not found", nil)
	}
	result := rowToDomain(row.ID, row.Name, row.AppID, row.Description, row.CreatedByID, row.UpdatedByID, row.CreatedAt, row.UpdatedAt, row.DeletedAt, row.Version)
	return &result, nil
}

func (r *roleRepo) InsertRole(ctx context.Context, ro *domain.Role) (*domain.Role, error) {
	db := r.getDB(ctx)
	row, err := r.q.SaveRole(ctx, db, roledb.SaveRoleParams{
		ID:          ro.ID,
		Name:        ro.Name,
		AppID:       val.PtrStr(ro.AppID),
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
	result := rowToDomain(row.ID, row.Name, row.AppID, row.Description, row.CreatedByID, row.UpdatedByID, row.CreatedAt, row.UpdatedAt, row.DeletedAt, row.Version)
	return &result, nil
}

func (r *roleRepo) RetryUpdateRole(ctx context.Context, id string, mutateFn func(*domain.Role) error) (*domain.Role, error) {
	var result *domain.Role
	err := transaction.WithTx(ctx, r.db, func(txCtx context.Context) error {
		ro, err := r.GetRoleByID(ctx, id)
		if err != nil {
			return err
		}

		if err := mutateFn(ro); err != nil {
			return err // business rule failed, don't retry
		}

		txFromCtx := transaction.TxFromCtx(txCtx)
		updated, err := r.q.UpdateRole(txCtx, txFromCtx, roledb.UpdateRoleParams{
			ID:          ro.ID,
			Name:        ro.Name,
			AppID:       val.PtrStr(ro.AppID),
			Description: val.PtrStr(ro.Description),
			UpdatedByID: val.PtrStr(ro.UpdatedByID),
			DeletedAt:   ro.DeletedAt,
			Version:     ro.Version,
		})
		if err != nil {
			// UPDATE ... RETURNING yields no row when id+version don't match
			// (sqlc emits raw ErrNoRows for non-SELECT :one), i.e. another
			// transaction bumped the version first → retryable conflict.
			if errors.Is(err, database.ErrNoRows) {
				return errs.NewConflictError("ROLE_UPDATE_CONFLICT", "role was updated by another transaction, please retry", nil)
			}
			if database.IsUniqueViolation(err) {
				return errs.NewDuplicateError("ROLE_NAME_ALREADY_EXISTS", "role name already exists", nil)
			}
			return err
		}

		mapper := rowToDomain(updated.ID, updated.Name, updated.AppID, updated.Description, updated.CreatedByID, updated.UpdatedByID, updated.CreatedAt, updated.UpdatedAt, updated.DeletedAt, updated.Version)
		result = &mapper
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
