package usecase

import (
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	userdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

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
		Salutation:         val.DerefStr(row.Salutation, ""),
		FirstName:          val.DerefStr(row.FirstName, ""),
		LastName:           val.DerefStr(row.LastName, ""),
		AvatarURL:          val.DerefStr(row.AvatarUrl, ""),
		LastLogin:          row.LastLogin,
		ChangePassRequired: row.ChangePassRequired,
		Locked:             row.Locked,
		Activated:          row.Activated,
		RefID:              val.DerefStr(row.RefID, ""),
		RefDescription:     val.DerefStr(row.RefDescription, ""),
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
		Salutation:         val.DerefStr(row.Salutation, ""),
		FirstName:          val.DerefStr(row.FirstName, ""),
		LastName:           val.DerefStr(row.LastName, ""),
		AvatarURL:          val.DerefStr(row.AvatarUrl, ""),
		LastLogin:          row.LastLogin,
		ChangePassRequired: row.ChangePassRequired,
		Locked:             row.Locked,
		Activated:          row.Activated,
		RefID:              val.DerefStr(row.RefID, ""),
		RefDescription:     val.DerefStr(row.RefDescription, ""),
		CreatedAt:          row.CreatedAt,
		UpdatedAt:          row.UpdatedAt,
	}
}
