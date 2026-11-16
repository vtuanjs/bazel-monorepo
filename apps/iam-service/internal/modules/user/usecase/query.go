package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	userdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

// GetCurrentUser loads the signed-in user and, when orgID is set, that org and
// the user's roles in it — one query.
func (q *Query) GetCurrentUser(ctx context.Context, orgID string) (*domain.CurrentUserOutput, error) {
	row, err := q.q.GetCurrentUser(ctx, q.getDB(ctx), userdb.GetCurrentUserParams{
		ID:    cserver.UserIDFromCtx(ctx),
		OrgID: val.PtrStr(orgID),
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("USER_NOT_FOUND", "user not found", nil)
	}
	return currentUserRowToOutput(*row), nil
}

func (q *Query) GetByID(ctx context.Context, id string) (*domain.UserOutput, error) {
	row, err := q.q.GetUserByID(ctx, q.getDB(ctx), userdb.GetUserByIDParams{ID: id})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("USER_NOT_FOUND", "user not found", nil)
	}
	return getByIDRowToOutput(*row), nil
}

func (q *Query) List(ctx context.Context, in domain.ListInput) ([]domain.UserOutput, int64, error) {
	limit := in.Limit
	if limit < 1 || limit > 100 {
		limit = 50
	}
	var role *userdb.UserRole
	if in.Role != nil {
		v := userdb.UserRole(*in.Role)
		role = &v
	}
	var search *string
	if in.Search != nil {
		v := "%" + *in.Search + "%"
		search = &v
	}
	rows, err := q.q.ListUsers(ctx, q.getDB(ctx), userdb.ListUsersParams{
		Role:      role,
		Activated: in.Activated,
		Locked:    in.Locked,
		Search:    search,
		Off:       int32(in.Offset),
		Lmt:       int32(limit),
	})
	if err != nil {
		return nil, 0, err
	}
	total, err := q.q.CountUsers(ctx, q.getDB(ctx), userdb.CountUsersParams{
		Role:      role,
		Activated: in.Activated,
		Locked:    in.Locked,
		Search:    search,
	})
	if err != nil {
		return nil, 0, err
	}
	out := make([]domain.UserOutput, len(rows))
	for i, row := range rows {
		out[i] = listUsersRowToOutput(row)
	}
	return out, total, nil
}

func getByIDRowToOutput(row userdb.GetUserByIDRow) *domain.UserOutput {
	var role domain.UserRole
	if row.Role != nil {
		role = domain.UserRole(*row.Role)
	}
	out := domain.UserOutput{
		ID:                 row.ID,
		Email:              row.Email,
		Role:               role,
		Name:               row.Name,
		Salutation:         val.DerefStr(row.Salutation),
		FirstName:          val.DerefStr(row.FirstName),
		LastName:           val.DerefStr(row.LastName),
		AvatarURL:          val.DerefStr(row.AvatarUrl),
		LastLogin:          row.LastLogin,
		ChangePassRequired: row.ChangePassRequired,
		Locked:             row.Locked,
		Activated:          row.Activated,
		RefID:              val.DerefStr(row.RefID),
		RefDescription:     val.DerefStr(row.RefDescription),
		CreatedAt:          row.CreatedAt,
		UpdatedAt:          row.UpdatedAt,
	}
	return &out
}

func listUsersRowToOutput(row userdb.ListUsersRow) domain.UserOutput {
	var role domain.UserRole
	if row.Role != nil {
		role = domain.UserRole(*row.Role)
	}
	return domain.UserOutput{
		ID:                 row.ID,
		Email:              row.Email,
		Role:               role,
		Name:               row.Name,
		Salutation:         val.DerefStr(row.Salutation),
		FirstName:          val.DerefStr(row.FirstName),
		LastName:           val.DerefStr(row.LastName),
		AvatarURL:          val.DerefStr(row.AvatarUrl),
		LastLogin:          row.LastLogin,
		ChangePassRequired: row.ChangePassRequired,
		Locked:             row.Locked,
		Activated:          row.Activated,
		RefID:              val.DerefStr(row.RefID),
		RefDescription:     val.DerefStr(row.RefDescription),
		CreatedAt:          row.CreatedAt,
		UpdatedAt:          row.UpdatedAt,
	}
}

func currentUserRowToOutput(row userdb.GetCurrentUserRow) *domain.CurrentUserOutput {
	var role domain.UserRole
	if row.Role != nil {
		role = domain.UserRole(*row.Role)
	}
	out := &domain.CurrentUserOutput{
		User: domain.UserOutput{
			ID:                 row.ID,
			Email:              row.Email,
			Role:               role,
			Name:               row.Name,
			Salutation:         val.DerefStr(row.Salutation),
			FirstName:          val.DerefStr(row.FirstName),
			LastName:           val.DerefStr(row.LastName),
			AvatarURL:          val.DerefStr(row.AvatarUrl),
			LastLogin:          row.LastLogin,
			ChangePassRequired: row.ChangePassRequired,
			Locked:             row.Locked,
			Activated:          row.Activated,
			RefID:              val.DerefStr(row.RefID),
			RefDescription:     val.DerefStr(row.RefDescription),
			CreatedAt:          row.CreatedAt,
			UpdatedAt:          row.UpdatedAt,
		},
		OrgRoles: make([]domain.OrgRoleInfo, len(row.OrgRoleIds)),
	}
	if row.OrgID != nil {
		out.Org = &domain.OrgInfo{
			ID:      *row.OrgID,
			Name:    val.DerefStr(row.OrgName),
			Code:    val.DerefStr(row.OrgCode),
			LogoURL: val.DerefStr(row.OrgLogoUrl),
		}
	}
	for i, id := range row.OrgRoleIds {
		out.OrgRoles[i] = domain.OrgRoleInfo{ID: id, Name: row.OrgRoleNames[i]}
	}
	return out
}
