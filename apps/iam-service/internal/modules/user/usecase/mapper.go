package usecase

import (
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	userdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func internalRoleToStr(r *userdb.InternalRole) *string {
	if r == nil {
		return nil
	}
	s := string(*r)
	return &s
}

func getByIDRowToOutput(row userdb.GetUserByIDRow) *domain.UserOutput {
	return &domain.UserOutput{
		ID:                 row.ID,
		Email:              row.Email,
		Role:               internalRoleToStr(row.Role),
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

func listUsersRowToOutput(row userdb.ListUsersRow) *domain.UserOutput {
	return &domain.UserOutput{
		ID:                 row.ID,
		Email:              row.Email,
		Role:               internalRoleToStr(row.Role),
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
