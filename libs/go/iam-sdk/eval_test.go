package iamsdk

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHashOrg_Pinned(t *testing.T) {
	t.Parallel()
	// Pinned FNV-1a 32-bit values, computed independently. If any of these
	// change, the SDK's rollout hash has diverged from the IAM server
	// (apps/iam-service/.../feature_flag/usecase/is_enabled.go) and percentage
	// rollouts will disagree across services.
	cases := []struct {
		flagID, orgID string
		want          uint32
	}{
		{"", "", 2166136261}, // FNV-1a 32-bit offset basis (hash of no bytes)
		{"flag-a", "org-1", 2694245087},
		{"checkout_v2", "acme", 3105796156},
	}
	for _, tc := range cases {
		assert.Equalf(t, tc.want, hashOrg(tc.flagID, tc.orgID), "hashOrg(%q,%q)", tc.flagID, tc.orgID)
	}
}

func TestHashOrg_OrderSensitive(t *testing.T) {
	t.Parallel()
	// The server concatenates flagID+orgID; swapping the order must change the hash.
	assert.NotEqual(t, hashOrg("a", "b"), hashOrg("b", "a"))
}

func TestEvalFlag(t *testing.T) {
	t.Parallel()

	t.Run("return false when flag disabled", func(t *testing.T) {
		assert.False(t, evalFlag(flag{id: "f", enabled: false, orgPercentage: 100}, "org-1"))
	})

	t.Run("return true when org in allowlist", func(t *testing.T) {
		f := flag{id: "f", enabled: true, orgIDs: map[string]struct{}{"org-1": {}}}
		assert.True(t, evalFlag(f, "org-1"))
	})

	t.Run("return false when enabled but org not allowlisted and percentage zero", func(t *testing.T) {
		f := flag{id: "f", enabled: true, orgIDs: map[string]struct{}{"org-2": {}}}
		assert.False(t, evalFlag(f, "org-1"))
	})

	t.Run("return true when percentage covers the org bucket", func(t *testing.T) {
		// threshold one above the org's bucket → included (strict <)
		f := flag{id: "f", enabled: true, orgPercentage: int32(hashOrg("f", "org-1")%100) + 1}
		assert.True(t, evalFlag(f, "org-1"))
	})

	t.Run("return false when percentage equals the org bucket", func(t *testing.T) {
		// threshold equal to the org's bucket → excluded (strict <)
		f := flag{id: "f", enabled: true, orgPercentage: int32(hashOrg("f", "org-1") % 100)}
		assert.False(t, evalFlag(f, "org-1"))
	})
}
