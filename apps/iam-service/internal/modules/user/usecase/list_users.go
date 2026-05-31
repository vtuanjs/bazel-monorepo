package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
)

func (q *Query) List(ctx context.Context, in domain.ListInput) ([]*domain.UserOutput, int64, error) {
	page, limit := in.Page, in.Limit
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	var status *domain.Status
	if in.Status != "" {
		s := domain.Status(in.Status)
		status = &s
	}
	users, total, err := q.Users.List(ctx, domain.ListParams{Status: status, Page: page, Limit: limit})
	if err != nil {
		return nil, 0, err
	}
	out := make([]*domain.UserOutput, len(users))
	for i, u := range users {
		out[i] = domain.ToOutput(u)
	}
	return out, total, nil
}
