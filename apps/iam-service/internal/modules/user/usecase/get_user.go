package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
)

func (q *query) GetCurrentUser(ctx context.Context, userID string) (*domain.UserOutput, error) {
	u, err := q.users.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(u), nil
}

func (q *query) GetByID(ctx context.Context, id string) (*domain.UserOutput, error) {
	u, err := q.users.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(u), nil
}
