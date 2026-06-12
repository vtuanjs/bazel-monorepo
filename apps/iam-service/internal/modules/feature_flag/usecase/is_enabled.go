package usecase

import (
	"context"
	"hash/fnv"

	ffdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/repository/db"
)

func hashOrg(featureFlagID, orgID string) uint32 {
	h := fnv.New32a()
	h.Write([]byte(featureFlagID + orgID))
	return h.Sum32()
}

// IsFeatureEnabled evaluates whether a feature flag is active for the given org.
//
// Evaluation order:
//  1. Flag not found → false (not an error)
//  2. deleted_at IS NOT NULL → false
//  3. enabled == false → false (global kill-switch)
//  4. org_id present in feature_flag_orgs → true (explicit allowlist)
//  5. org_percentage > 0 → deterministic hash rollout
//  6. Default → false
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
	exists, err := q.q.ExistsFeatureFlagOrg(ctx, q.getDB(ctx), ffdb.ExistsFeatureFlagOrgParams{
		FeatureFlagID: flag.ID,
		OrgID:         orgID,
	})
	if err != nil {
		return false, err
	}
	if exists {
		return true, nil
	}
	if flag.OrgPercentage > 0 {
		return hashOrg(flag.ID, orgID)%100 < uint32(flag.OrgPercentage), nil
	}
	return false, nil
}
