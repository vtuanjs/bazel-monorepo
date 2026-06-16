package usecase

import (
	"context"

	ffdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/repository/db"
)

// IsFeatureEnabled evaluates whether a feature flag is active for the given org.
//
// Evaluation order:
//  1. Flag not found → false (not an error)
//  2. deleted_at IS NOT NULL → false
//  3. enabled == false → false (global kill-switch)
//  4. inverse == true  (denylist) → false when the org is listed, otherwise true
//  5. inverse == false (allowlist) → true when the org is listed, otherwise false
func (q *query) IsFeatureEnabled(ctx context.Context, name string, orgID string) (bool, error) {
	row, err := q.q.GetFeatureFlagByName(ctx, q.getDB(ctx), ffdb.GetFeatureFlagByNameParams{Name: name})
	if err != nil {
		return false, err
	}
	if row == nil {
		return false, nil
	}
	flag := featureFlagToDomain(*row)
	if flag.DeletedAt != nil {
		return false, nil
	}
	if !flag.Enabled {
		return false, nil
	}

	listed, err := q.q.ExistsFeatureFlagOrg(ctx, q.getDB(ctx), ffdb.ExistsFeatureFlagOrgParams{
		FeatureFlagID: flag.ID,
		OrgID:         orgID,
	})
	if err != nil {
		return false, err
	}

	if flag.Inverse {
		// Denylist: enabled for everyone except orgs in the list.
		return !listed, nil
	}
	// Allowlist: enabled only for orgs in the list.
	return listed, nil
}
