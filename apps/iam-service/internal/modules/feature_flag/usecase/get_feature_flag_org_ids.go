package usecase

import "context"

// GetFeatureFlagOrgIDs returns the list of org IDs explicitly enabled for the given feature flag.
func (q *Query) GetFeatureFlagOrgIDs(ctx context.Context, featureFlagID string) ([]string, error) {
	return q.repo.ListOrgsByFlagID(ctx, featureFlagID)
}
