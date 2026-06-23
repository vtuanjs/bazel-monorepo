package repository

import (
	"context"
	"errors"
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
	"github.com/vtuanjsorg/monorepo/libs/go/val"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	userdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/repository/db"
)

type userRepo struct {
	db database.Pool
	q  userdb.Querier
}

func NewPostgres(db database.Pool) domain.UserRepository {
	return &userRepo{db: db, q: userdb.New()}
}

func (r *userRepo) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return r.db
}

func ToDomainRole(r userdb.UserRole) domain.UserRole {
	return domain.UserRole(r)
}

func RowToDomain(
	id, email, password, name string,
	role *userdb.UserRole,
	salutation, firstName, lastName, avatarURL *string,
	lastLogin *time.Time,
	changePassRequired, locked, activated bool,
	refID, refDescription *string,
	createdAt time.Time,
	updatedAt, deletedAt *time.Time,
	version int32,
	createdByID, updatedByID *string,
) domain.User {
	var domainRole domain.UserRole
	if role != nil {
		domainRole = ToDomainRole(*role)
	}
	return domain.User{
		ID:                 id,
		Email:              email,
		Password:           password,
		Role:               domainRole,
		Name:               name,
		Salutation:         val.DerefStr(salutation, ""),
		FirstName:          val.DerefStr(firstName, ""),
		LastName:           val.DerefStr(lastName, ""),
		AvatarURL:          val.DerefStr(avatarURL, ""),
		LastLogin:          lastLogin,
		ChangePassRequired: changePassRequired,
		Locked:             locked,
		Activated:          activated,
		RefID:              val.DerefStr(refID, ""),
		RefDescription:     val.DerefStr(refDescription, ""),
		CreatedAt:          createdAt,
		UpdatedAt:          updatedAt,
		DeletedAt:          deletedAt,
		Version:            version,
		CreatedByID:        val.DerefStr(createdByID, ""),
		UpdatedByID:        val.DerefStr(updatedByID, ""),
	}
}

func UserCodeToDomain(row userdb.UserCode) domain.UserCode {
	return domain.UserCode{
		ID:        row.ID,
		UserID:    row.UserID,
		Code:      row.Code,
		Kind:      row.Kind,
		ExpiresAt: row.ExpiresAt,
		UsedAt:    row.UsedAt,
		CreatedAt: row.CreatedAt,
	}
}

func ToDBRole(role domain.UserRole) userdb.UserRole {
	return userdb.UserRole(role)
}

func (r *userRepo) GetUserByID(ctx context.Context, id string) (*domain.User, error) {
	db := r.getDB(ctx)
	row, err := r.q.GetUserByID(ctx, db, userdb.GetUserByIDParams{ID: id})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("USER_NOT_FOUND", "user not found", nil)
	}
	result := RowToDomain(row.ID, row.Email, row.Password, row.Name, row.Role,
		row.Salutation, row.FirstName, row.LastName, row.AvatarUrl,
		row.LastLogin, row.ChangePassRequired, row.Locked, row.Activated,
		row.RefID, row.RefDescription, row.CreatedAt, row.UpdatedAt, row.DeletedAt,
		row.Version, row.CreatedByID, row.UpdatedByID)
	return &result, nil
}

func (r *userRepo) InsertUser(ctx context.Context, u *domain.User) (*domain.User, error) {
	db := r.getDB(ctx)
	role := ToDBRole(u.Role)
	row, err := r.q.SaveUser(ctx, db, userdb.SaveUserParams{
		ID:                 u.ID,
		Email:              u.Email,
		Password:           u.Password,
		Role:               &role,
		Name:               u.Name,
		Salutation:         val.PtrStr(u.Salutation),
		FirstName:          val.PtrStr(u.FirstName),
		LastName:           val.PtrStr(u.LastName),
		AvatarUrl:          val.PtrStr(u.AvatarURL),
		LastLogin:          u.LastLogin,
		ChangePassRequired: u.ChangePassRequired,
		Locked:             u.Locked,
		Activated:          u.Activated,
		RefID:              val.PtrStr(u.RefID),
		RefDescription:     val.PtrStr(u.RefDescription),
		CreatedByID:        val.PtrStr(u.CreatedByID),
		UpdatedByID:        val.PtrStr(u.UpdatedByID),
		DeletedAt:          u.DeletedAt,
	})
	if err != nil {
		if database.IsUniqueViolation(err) {
			return nil, errs.NewDuplicateError("EMAIL_ALREADY_EXISTS", "email already registered", nil)
		}
		return nil, err
	}
	result := RowToDomain(row.ID, row.Email, row.Password, row.Name, row.Role,
		row.Salutation, row.FirstName, row.LastName, row.AvatarUrl,
		row.LastLogin, row.ChangePassRequired, row.Locked, row.Activated,
		row.RefID, row.RefDescription, row.CreatedAt, row.UpdatedAt, row.DeletedAt,
		row.Version, row.CreatedByID, row.UpdatedByID)
	return &result, nil
}

func (r *userRepo) RetryUpdateUser(ctx context.Context, id string, mutateFn func(*domain.User) error) (*domain.User, error) {
	var result *domain.User
	err := transaction.WithTx(ctx, r.db, func(txCtx context.Context) error {
		u, err := r.GetUserByID(ctx, id) // current state + version
		if err != nil {
			return err
		}

		if err := mutateFn(u); err != nil {
			return err // business rule failed, don't retry
		}

		txFromCtx := transaction.TxFromCtx(txCtx)
		dbRole := ToDBRole(u.Role)
		updated, err := r.q.UpdateUser(txCtx, txFromCtx, userdb.UpdateUserParams{
			ID:                 u.ID,
			Email:              u.Email,
			Password:           u.Password,
			Role:               &dbRole,
			Name:               u.Name,
			Salutation:         val.PtrStr(u.Salutation),
			FirstName:          val.PtrStr(u.FirstName),
			LastName:           val.PtrStr(u.LastName),
			AvatarUrl:          val.PtrStr(u.AvatarURL),
			LastLogin:          u.LastLogin,
			ChangePassRequired: u.ChangePassRequired,
			Locked:             u.Locked,
			Activated:          u.Activated,
			RefID:              val.PtrStr(u.RefID),
			RefDescription:     val.PtrStr(u.RefDescription),
			DeletedAt:          u.DeletedAt,
			UpdatedByID:        val.PtrStr(u.UpdatedByID),
			Version:            u.Version,
		})
		if err != nil {
			// UPDATE ... RETURNING yields no row when id+version don't match
			// (sqlc emits raw ErrNoRows for non-SELECT :one), i.e. another
			// transaction bumped the version first → retryable conflict.
			if errors.Is(err, database.ErrNoRows) {
				return errs.NewConflictError("USER_UPDATE_CONFLICT", "user was updated by another transaction, please retry", nil)
			}
			if database.IsUniqueViolation(err) {
				return errs.NewDuplicateError("EMAIL_ALREADY_EXISTS", "email already registered", nil)
			}
			return err
		}

		mapper := RowToDomain(updated.ID, updated.Email, updated.Password, updated.Name, updated.Role,
			updated.Salutation, updated.FirstName, updated.LastName, updated.AvatarUrl,
			updated.LastLogin, updated.ChangePassRequired, updated.Locked, updated.Activated,
			updated.RefID, updated.RefDescription, updated.CreatedAt, updated.UpdatedAt, updated.DeletedAt,
			updated.Version, updated.CreatedByID, updated.UpdatedByID)
		result = &mapper
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (r *userRepo) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	db := r.getDB(ctx)
	row, err := r.q.GetUserByEmail(ctx, db, userdb.GetUserByEmailParams{Email: email})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("USER_NOT_FOUND", "user not found", nil)
	}
	result := RowToDomain(row.ID, row.Email, row.Password, row.Name, row.Role,
		row.Salutation, row.FirstName, row.LastName, row.AvatarUrl,
		row.LastLogin, row.ChangePassRequired, row.Locked, row.Activated,
		row.RefID, row.RefDescription, row.CreatedAt, row.UpdatedAt, row.DeletedAt,
		row.Version, row.CreatedByID, row.UpdatedByID)
	return &result, nil
}

func (r *userRepo) SaveCode(ctx context.Context, code *domain.UserCode) error {
	if code.ID == "" {
		code.ID = idutil.Uuidv7()
	}
	return r.q.InsertUserCode(ctx, r.getDB(ctx), userdb.InsertUserCodeParams{
		ID:        code.ID,
		UserID:    code.UserID,
		Code:      code.Code,
		Kind:      code.Kind,
		ExpiresAt: code.ExpiresAt,
	})
}

func (r *userRepo) FindCode(ctx context.Context, code, kind string) (*domain.UserCode, error) {
	row, err := r.q.FindUserCode(ctx, r.getDB(ctx), userdb.FindUserCodeParams{
		Code: code,
		Kind: kind,
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("USER_CODE_NOT_FOUND", "user code not found", nil)
	}
	uc := UserCodeToDomain(*row)
	return &uc, nil
}

func (r *userRepo) MarkCodeUsed(ctx context.Context, id string) error {
	return r.q.MarkUserCodeUsed(ctx, r.getDB(ctx), userdb.MarkUserCodeUsedParams{ID: id})
}
