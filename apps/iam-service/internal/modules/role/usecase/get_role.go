package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain"
)

func (q *Query) GetByID(ctx context.Context, id string) (*domain.RoleOutput, error) {
	r, err := q.Roles.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(r), nil
}
