package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/domain"
)

func (q *Query) GetFeatureFlag(ctx context.Context, id string) (*domain.FeatureFlag, error) {
	return q.repo.GetByID(ctx, id)
}
