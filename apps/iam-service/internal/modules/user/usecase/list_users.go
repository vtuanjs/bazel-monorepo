package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
)

func (q *Query) List(ctx context.Context, in domain.ListInput) ([]*domain.UserOutput, int64, error) {
	skip, limit := in.Skip, in.Limit
	if limit < 1 || limit > 100 {
		limit = 50
	}
	users, total, err := q.Users.List(ctx, domain.ListParams{
		IsInternal: in.IsInternal,
		Activated:  in.Activated,
		Locked:     in.Locked,
		Skip:       skip,
		Limit:      limit,
	})
	if err != nil {
		return nil, 0, err
	}
	out := make([]*domain.UserOutput, len(users))
	for i, u := range users {
		out[i] = domain.ToOutput(u)
	}
	return out, total, nil
}
