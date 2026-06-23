package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/domain"
	ffdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/repository/db"
)

func (q *query) ListFeatureFlags(ctx context.Context, input domain.ListFeatureFlagsInput) (*domain.ListFeatureFlagsResult, error) {
	limit := int32(input.Limit)
	if limit <= 0 {
		limit = 50
	}
	rows, err := q.q.ListFeatureFlags(ctx, q.getDB(ctx), ffdb.ListFeatureFlagsParams{
		Limit:  limit,
		Offset: int32(input.Offset),
	})
	if err != nil {
		return nil, err
	}
	total, err := q.q.CountFeatureFlags(ctx, q.getDB(ctx))
	if err != nil {
		return nil, err
	}
	flags := make([]domain.FeatureFlag, len(rows))
	for i, row := range rows {
		flags[i] = featureFlagToDomain(row)
	}
	return &domain.ListFeatureFlagsResult{Items: flags, Total: int(total)}, nil
}
