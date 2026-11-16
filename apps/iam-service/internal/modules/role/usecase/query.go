package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain"
	roledb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func (q *Query) GetByID(ctx context.Context, id string) (*domain.RoleOutput, error) {
	row, err := q.q.GetRoleByID(ctx, q.getDB(ctx), roledb.GetRoleByIDParams{ID: id})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ROLE_NOT_FOUND", "role not found", nil)
	}
	return getRoleByIDRowToOutput(*row), nil
}

func (q *Query) List(ctx context.Context) ([]domain.RoleOutput, error) {
	rows, err := q.q.ListRoles(ctx, q.getDB(ctx))
	if err != nil {
		return nil, err
	}
	out := make([]domain.RoleOutput, len(rows))
	for i, row := range rows {
		out[i] = listRolesRowToOutput(row)
	}
	return out, nil
}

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
