package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/domain"
	ffdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/repository/db"
)

// ListOrgs returns a paginated list of organizations for the flag-admin picker,
// each marked with whether it is currently linked to the given feature flag.
func (q *query) ListOrgs(ctx context.Context, input domain.ListOrgsInput) (*domain.ListOrgsResult, error) {
	limit := int32(input.Limit)
	if limit <= 0 {
		limit = 50
	}
	rows, err := q.q.ListOrgsForFeatureFlag(ctx, q.getDB(ctx), ffdb.ListOrgsForFeatureFlagParams{
		FeatureFlagID: input.FeatureFlagID,
		Limit:         limit,
		Offset:        int32(input.Offset),
	})
	if err != nil {
		return nil, err
	}
	total, err := q.q.CountOrgs(ctx, q.getDB(ctx))
	if err != nil {
		return nil, err
	}
	orgs := make([]domain.OrgOption, len(rows))
	for i, row := range rows {
		orgs[i] = orgOptionToDomain(row)
	}
	return &domain.ListOrgsResult{Items: orgs, Total: int(total)}, nil
}
