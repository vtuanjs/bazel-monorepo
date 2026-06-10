package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
	"github.com/vtuanjsorg/monorepo/libs/go/val"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	userdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/repository/db"
)

type userRepo struct {
	db userdb.DBTX
	q  userdb.Querier
}

func NewPostgres(db userdb.DBTX) domain.UserRepository {
	return &userRepo{db: db, q: userdb.New()}
}

func (r *userRepo) getDB(ctx context.Context) userdb.DBTX {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return r.db
}

func internalRoleToStr(r *userdb.InternalRole) *string {
	if r == nil {
		return nil
	}
	s := string(*r)
	return &s
}

func rowToDomain(
	id, email, password, name string,
	role *userdb.InternalRole,
	salutation, firstName, lastName, avatarURL *string,
	lastLogin *time.Time,
	changePassRequired, locked, activated bool,
	refID, refDescription *string,
	createdAt time.Time,
	updatedAt, deletedAt *time.Time,
	version int32,
	createdByID, updatedByID *string,
) domain.User {
	return domain.User{
		ID:                 id,
		Email:              email,
		Password:           password,
		Role:               internalRoleToStr(role),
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
		Version:            int(version),
		CreatedByID:        val.DerefStr(createdByID, ""),
		UpdatedByID:        val.DerefStr(updatedByID, ""),
	}
}

func userCodeToDomain(row userdb.UserCode) domain.UserCode {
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

func (r *userRepo) GetUserByIDForCmd(ctx context.Context, id string) (*domain.User, error) {
	db := r.getDB(ctx)
	row, err := r.q.GetUserByIDForCmd(ctx, db, userdb.GetUserByIDForCmdParams{ID: id})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("USER_NOT_FOUND", "user not found", nil)
	}
	result := rowToDomain(row.ID, row.Email, row.Password, row.Name, row.Role,
		row.Salutation, row.FirstName, row.LastName, row.AvatarUrl,
		row.LastLogin, row.ChangePassRequired, row.Locked, row.Activated,
		row.RefID, row.RefDescription, row.CreatedAt, row.UpdatedAt, row.DeletedAt,
		row.Version, row.CreatedByID, row.UpdatedByID)
	return &result, nil
}

func (r *userRepo) SaveUser(ctx context.Context, u *domain.User) (*domain.User, error) {
	db := r.getDB(ctx)
	var role *userdb.InternalRole
	if u.Role != nil {
		v := userdb.InternalRole(*u.Role)
		role = &v
	}
	row, err := r.q.SaveUser(ctx, db, userdb.SaveUserParams{
		ID:                 u.ID,
		Email:              u.Email,
		Password:           u.Password,
		Role:               role,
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
	result := rowToDomain(row.ID, row.Email, row.Password, row.Name, row.Role,
		row.Salutation, row.FirstName, row.LastName, row.AvatarUrl,
		row.LastLogin, row.ChangePassRequired, row.Locked, row.Activated,
		row.RefID, row.RefDescription, row.CreatedAt, row.UpdatedAt, row.DeletedAt,
		row.Version, row.CreatedByID, row.UpdatedByID)
	return &result, nil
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
	result := rowToDomain(row.ID, row.Email, row.Password, row.Name, row.Role,
		row.Salutation, row.FirstName, row.LastName, row.AvatarUrl,
		row.LastLogin, row.ChangePassRequired, row.Locked, row.Activated,
		row.RefID, row.RefDescription, row.CreatedAt, row.UpdatedAt, row.DeletedAt,
		row.Version, row.CreatedByID, row.UpdatedByID)
	return &result, nil
}

func (r *userRepo) SaveCode(ctx context.Context, code *domain.UserCode) error {
	if code.ID == "" {
		code.ID = uuid.Must(uuid.NewV7()).String()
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
	uc := userCodeToDomain(*row)
	return &uc, nil
}

func (r *userRepo) MarkCodeUsed(ctx context.Context, id string) error {
	return r.q.MarkUserCodeUsed(ctx, r.getDB(ctx), userdb.MarkUserCodeUsedParams{ID: id})
}
