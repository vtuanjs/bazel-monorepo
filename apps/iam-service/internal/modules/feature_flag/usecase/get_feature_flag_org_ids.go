package usecase

import (
	"context"

	ffdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/repository/db"
)

// GetFeatureFlagOrgIDs returns the list of org IDs explicitly enabled for the given feature flag.
func (q *query) GetFeatureFlagOrgIDs(ctx context.Context, featureFlagID string) ([]string, error) {
	return q.q.ListOrgsByFlagID(ctx, q.getDB(ctx), ffdb.ListOrgsByFlagIDParams{FeatureFlagID: featureFlagID})
}
