package usecase

import (
	"context"
	"hash/fnv"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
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
func (q *Query) IsFeatureEnabled(ctx context.Context, name string, orgID string) (bool, error) {
	flag, err := q.repo.GetByName(ctx, name)
	if err != nil {
		if errs.IsCode(err, errs.CodeNotFoundError) {
			return false, nil
		}
		return false, err
	}
	if flag.DeletedAt != nil {
		return false, nil
	}
	if !flag.Enabled {
		return false, nil
	}
	exists, err := q.repo.ExistsFeatureFlagOrg(ctx, flag.ID, orgID)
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

// ensure Query implements FeatureFlagQueryPort
var _ domain.FeatureFlagQueryPort = (*Query)(nil)

// ensure Command implements FeatureFlagCommandPort
var _ domain.FeatureFlagCommandPort = (*Command)(nil)
