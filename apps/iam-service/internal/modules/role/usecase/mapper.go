package usecase

import (
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain"
	roledb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func getRoleByIDRowToOutput(row roledb.GetRoleByIDRow) *domain.RoleOutput {
	return &domain.RoleOutput{
		ID:          row.ID,
		Name:        row.Name,
		AppID:       val.DerefStr(row.AppID),
		Description: val.DerefStr(row.Description),
		CreatedAt:   row.CreatedAt,
	}
}

func listRolesRowToOutput(row roledb.ListRolesRow) domain.RoleOutput {
	return domain.RoleOutput{
		ID:          row.ID,
		Name:        row.Name,
		AppID:       val.DerefStr(row.AppID),
		Description: val.DerefStr(row.Description),
		CreatedAt:   row.CreatedAt,
	}
}
