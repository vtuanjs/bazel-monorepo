package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/tracing"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	userdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/repository/db"
)

type userRepo struct {
	db userdb.DBTX
	q  userdb.Querier
}

func NewPostgres(db userdb.DBTX) domain.UserRepository {
	return &userRepo{db: db, q: userdb.New(db)}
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

func userByIDRowToDomain(row *userdb.GetUserByIDRow) *domain.User {
	u := &domain.User{
		ID:                 row.ID,
		Email:              row.Email,
		Password:           row.Password,
		Role:               internalRoleToStr(row.Role),
		Name:               row.Name,
		ChangePassRequired: row.ChangePassRequired,
		Locked:             row.Locked,
		Activated:          row.Activated,
		CreatedAt:          row.CreatedAt,
		Version:            int(row.Version),
		DeletedAt:          row.DeletedAt,
		UpdatedAt:          row.UpdatedAt,
	}
	if row.Salutation != nil {
		u.Salutation = *row.Salutation
	}
	if row.FirstName != nil {
		u.FirstName = *row.FirstName
	}
	if row.LastName != nil {
		u.LastName = *row.LastName
	}
	if row.AvatarUrl != nil {
		u.AvatarURL = *row.AvatarUrl
	}
	if row.LastLogin != nil {
		u.LastLogin = row.LastLogin
	}
	if row.RefID != nil {
		u.RefID = *row.RefID
	}
	if row.RefDescription != nil {
		u.RefDescription = *row.RefDescription
	}
	if row.CreatedByID != nil {
		u.CreatedByID = *row.CreatedByID
	}
	if row.UpdatedByID != nil {
		u.UpdatedByID = *row.UpdatedByID
	}
	return u
}

func userByEmailRowToDomain(row *userdb.GetUserByEmailRow) *domain.User {
	u := &domain.User{
		ID:                 row.ID,
		Email:              row.Email,
		Password:           row.Password,
		Role:               internalRoleToStr(row.Role),
		Name:               row.Name,
		ChangePassRequired: row.ChangePassRequired,
		Locked:             row.Locked,
		Activated:          row.Activated,
		CreatedAt:          row.CreatedAt,
		Version:            int(row.Version),
		DeletedAt:          row.DeletedAt,
		UpdatedAt:          row.UpdatedAt,
	}
	if row.Salutation != nil {
		u.Salutation = *row.Salutation
	}
	if row.FirstName != nil {
		u.FirstName = *row.FirstName
	}
	if row.LastName != nil {
		u.LastName = *row.LastName
	}
	if row.AvatarUrl != nil {
		u.AvatarURL = *row.AvatarUrl
	}
	if row.LastLogin != nil {
		u.LastLogin = row.LastLogin
	}
	if row.RefID != nil {
		u.RefID = *row.RefID
	}
	if row.RefDescription != nil {
		u.RefDescription = *row.RefDescription
	}
	if row.CreatedByID != nil {
		u.CreatedByID = *row.CreatedByID
	}
	if row.UpdatedByID != nil {
		u.UpdatedByID = *row.UpdatedByID
	}
	return u
}

func listUsersRowToDomain(row *userdb.ListUsersRow) *domain.User {
	u := &domain.User{
		ID:                 row.ID,
		Email:              row.Email,
		Password:           row.Password,
		Role:               internalRoleToStr(row.Role),
		Name:               row.Name,
		ChangePassRequired: row.ChangePassRequired,
		Locked:             row.Locked,
		Activated:          row.Activated,
		CreatedAt:          row.CreatedAt,
		Version:            int(row.Version),
		DeletedAt:          row.DeletedAt,
		UpdatedAt:          row.UpdatedAt,
	}
	if row.Salutation != nil {
		u.Salutation = *row.Salutation
	}
	if row.FirstName != nil {
		u.FirstName = *row.FirstName
	}
	if row.LastName != nil {
		u.LastName = *row.LastName
	}
	if row.AvatarUrl != nil {
		u.AvatarURL = *row.AvatarUrl
	}
	if row.LastLogin != nil {
		u.LastLogin = row.LastLogin
	}
	if row.RefID != nil {
		u.RefID = *row.RefID
	}
	if row.RefDescription != nil {
		u.RefDescription = *row.RefDescription
	}
	if row.CreatedByID != nil {
		u.CreatedByID = *row.CreatedByID
	}
	if row.UpdatedByID != nil {
		u.UpdatedByID = *row.UpdatedByID
	}
	return u
}

func (r *userRepo) Save(ctx context.Context, u *domain.User) error {
	db := r.getDB(ctx)
	var salutation *string
	if u.Salutation != "" {
		salutation = &u.Salutation
	}
	var refID *string
	if u.RefID != "" {
		refID = &u.RefID
	}
	var refDesc *string
	if u.RefDescription != "" {
		refDesc = &u.RefDescription
	}
	var createdByID *string
	if u.CreatedByID != "" {
		createdByID = &u.CreatedByID
	}
	var role *userdb.InternalRole
	if u.Role != nil {
		v := userdb.InternalRole(*u.Role)
		role = &v
	}
	return r.q.InsertUser(ctx, db, userdb.InsertUserParams{
		ID:                 u.ID,
		Email:              u.Email,
		Password:           u.Password,
		Role:               role,
		Name:               u.Name,
		Salutation:         salutation,
		FirstName:          &u.FirstName,
		LastName:           &u.LastName,
		ChangePassRequired: u.ChangePassRequired,
		Activated:          u.Activated,
		Locked:             u.Locked,
		RefID:              refID,
		RefDescription:     refDesc,
		CreatedByID:        createdByID,
	})
}

func (r *userRepo) FindByID(ctx context.Context, id string) (*domain.User, error) {
	db := r.getDB(ctx)
	row, err := r.q.GetUserByID(ctx, db, userdb.GetUserByIDParams{ID: id})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, domain.ErrNotFound
	}
	return userByIDRowToDomain(row), nil
}

func (r *userRepo) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	db := r.getDB(ctx)
	row, err := r.q.GetUserByEmail(ctx, db, userdb.GetUserByEmailParams{Email: email})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, domain.ErrNotFound
	}
	return userByEmailRowToDomain(row), nil
}

func (r *userRepo) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	db := r.getDB(ctx)
	row, err := r.q.GetUserByEmail(ctx, db, userdb.GetUserByEmailParams{Email: email})
	if err != nil {
		return false, err
	}
	return row != nil, nil
}

func (r *userRepo) Update(ctx context.Context, u *domain.User) error {
	db := r.getDB(ctx)
	now := time.Now().UTC()
	var salutation *string
	if u.Salutation != "" {
		salutation = &u.Salutation
	}
	var avatarURL *string
	if u.AvatarURL != "" {
		avatarURL = &u.AvatarURL
	}
	var updatedByID *string
	if u.UpdatedByID != "" {
		updatedByID = &u.UpdatedByID
	}
	return r.q.UpdateUser(ctx, db, userdb.UpdateUserParams{
		ID:                 u.ID,
		Name:               u.Name,
		Salutation:         salutation,
		FirstName:          &u.FirstName,
		LastName:           &u.LastName,
		AvatarUrl:          avatarURL,
		ChangePassRequired: u.ChangePassRequired,
		Locked:             u.Locked,
		Activated:          u.Activated,
		Password:           u.Password,
		UpdatedAt:          &now,
		UpdatedByID:        updatedByID,
	})
}

func (r *userRepo) Delete(ctx context.Context, id string) error {
	db := r.getDB(ctx)
	return r.q.DeleteUser(ctx, db, userdb.DeleteUserParams{ID: id})
}

func (r *userRepo) List(ctx context.Context, params domain.ListParams) ([]*domain.User, int64, error) {
	db := r.getDB(ctx)
	var role *userdb.InternalRole
	if params.Role != nil {
		v := userdb.InternalRole(*params.Role)
		role = &v
	}
	rows, err := r.q.ListUsers(ctx, db, userdb.ListUsersParams{
		Role:      role,
		Activated: params.Activated,
		Locked:    params.Locked,
		Off:       int32(params.Skip),
		Lmt:       int32(params.Limit),
	})
	if err != nil {
		return nil, 0, err
	}
	total, err := r.q.CountUsers(ctx, db, userdb.CountUsersParams{
		Role:      role,
		Activated: params.Activated,
		Locked:    params.Locked,
	})
	if err != nil {
		return nil, 0, err
	}
	users := make([]*domain.User, len(rows))
	for i, row := range rows {
		users[i] = listUsersRowToDomain(row)
	}
	return users, total, nil
}

// SaveCode inserts a new user_codes row.
func (r *userRepo) SaveCode(ctx context.Context, code *domain.UserCode) error {
	ctx, span := tracing.StartTracing(ctx, "userRepo.SaveCode")
	defer span.End()
	if code.ID == "" {
		code.ID = uuid.Must(uuid.NewV7()).String()
	}
	db := r.getDB(ctx)
	now := time.Now().UTC()
	_, err := db.Exec(ctx,
		`INSERT INTO user_codes (id, user_id, code, kind, expires_at, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		code.ID, code.UserID, code.Code, code.Kind, code.ExpiresAt, now,
	)
	return err
}

// FindCode retrieves a user_codes row by code + kind.
func (r *userRepo) FindCode(ctx context.Context, code, kind string) (*domain.UserCode, error) {
	ctx, span := tracing.StartTracing(ctx, "userRepo.FindCode")
	defer span.End()
	db := r.getDB(ctx)
	row := db.QueryRow(ctx,
		`SELECT id, user_id, code, kind, expires_at, used_at, created_at
		 FROM user_codes
		 WHERE code = $1 AND kind = $2
		 LIMIT 1`,
		code, kind,
	)
	var uc domain.UserCode
	err := row.Scan(&uc.ID, &uc.UserID, &uc.Code, &uc.Kind, &uc.ExpiresAt, &uc.UsedAt, &uc.CreatedAt)
	if errors.Is(err, database.ErrNoRows) {
		return nil, domain.ErrCodeNotFound
	}
	if err != nil {
		return nil, err
	}
	return &uc, nil
}

// MarkCodeUsed sets used_at = now() for the given code ID.
func (r *userRepo) MarkCodeUsed(ctx context.Context, id string) error {
	ctx, span := tracing.StartTracing(ctx, "userRepo.MarkCodeUsed")
	defer span.End()
	db := r.getDB(ctx)
	_, err := db.Exec(ctx,
		`UPDATE user_codes SET used_at = now() WHERE id = $1`,
		id,
	)
	return err
}
