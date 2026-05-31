package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain"
)

func (q *Query) List(ctx context.Context) ([]*domain.RoleOutput, error) {
	roles, err := q.Roles.List(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*domain.RoleOutput, len(roles))
	for i, r := range roles {
		out[i] = domain.ToOutput(r)
	}
	return out, nil
}
