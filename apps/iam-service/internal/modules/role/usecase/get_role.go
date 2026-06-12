package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain"
	roledb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func (q *query) GetByID(ctx context.Context, id string) (*domain.RoleOutput, error) {
	row, err := q.q.GetRoleByID(ctx, q.getDB(ctx), roledb.GetRoleByIDParams{ID: id})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ROLE_NOT_FOUND", "role not found", nil)
	}
	return getRoleByIDRowToOutput(*row), nil
}
