package iamsdk

import "hash/fnv"

// hashOrg replicates the IAM server's rollout hash EXACTLY
// (apps/iam-service/internal/modules/feature_flag/usecase/is_enabled.go):
// FNV-1a 32-bit over (featureFlagID + orgID). It is pinned by a cross-check
// test so it can never silently diverge from the server — divergence would make
// percentage rollouts disagree across services.
func hashOrg(featureFlagID, orgID string) uint32 {
	h := fnv.New32a()
	h.Write([]byte(featureFlagID + orgID))
	return h.Sum32()
}

// evalFlag mirrors the server's IsFeatureEnabled evaluation for a flag already
// known to be present in the cache (the "not found" and "deleted" cases are
// handled by the caller via cache membership):
//
//	enabled == false    -> false (global kill-switch)
//	orgID in allowlist  -> true
//	org_percentage > 0  -> hashOrg(id, org) % 100 < org_percentage
//	default             -> false
func evalFlag(f flag, orgID string) bool {
	if !f.enabled {
		return false
	}
	if _, ok := f.orgIDs[orgID]; ok {
		return true
	}
	if f.orgPercentage > 0 {
		return hashOrg(f.id, orgID)%100 < uint32(f.orgPercentage)
	}
	return false
}
