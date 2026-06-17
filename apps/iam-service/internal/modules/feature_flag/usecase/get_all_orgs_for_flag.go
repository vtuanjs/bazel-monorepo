package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/domain"
	ffdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/repository/db"
)

func (q *query) GetAllOrgsForFlag(ctx context.Context, featureFlagID string) (*domain.GetAllOrgsForFlagResult, error) {
	rows, err := q.q.GetOrgsForFlag(ctx, q.getDB(ctx), ffdb.GetOrgsForFlagParams{FeatureFlagID: featureFlagID})
	if err != nil {
		return nil, err
	}
	items := make([]domain.OrgItem, len(rows))
	for i, r := range rows {
		items[i] = domain.OrgItem{ID: r.ID, Name: r.Name}
	}
	return &domain.GetAllOrgsForFlagResult{Items: items}, nil
}
