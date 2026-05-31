package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
)

func (q *Query) GetByID(ctx context.Context, id string) (*domain.UserOutput, error) {
	u, err := q.Users.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(u), nil
}
