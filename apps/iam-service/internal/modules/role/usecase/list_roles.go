package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain"
)

func (q *query) List(ctx context.Context) ([]domain.RoleOutput, error) {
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
