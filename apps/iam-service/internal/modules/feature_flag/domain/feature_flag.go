package domain

import (
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

// FeatureFlag represents a feature flag entry.
type FeatureFlag struct {
	ID          string
	CreatedAt   time.Time
	UpdatedAt   *time.Time
	DeletedAt   *time.Time
	Version     int
	CreatedByID *string
	UpdatedByID *string
	Name        string
	Description *string
	Enabled     bool
	// Inverse flips the meaning of the org list: when false the linked orgs are
	// an allowlist (only they are enabled); when true they are a denylist (they
	// are disabled and every other org is enabled).
	Inverse bool
}

// Update applies the admin-editable fields of in. The org list (in.OrgIDs) is
// reconciled separately by the usecase (see DiffOrgIDs).
func (f *FeatureFlag) Update(in UpdateFeatureFlagInput) {
	f.Description = val.PtrStr(in.Description)
	f.Enabled = in.Enabled
	f.Inverse = in.Inverse
}

// MarkUpdated stamps the audit fields for a mutation made by actorID. Call it
// alongside every state-change method; version is bumped by the UPDATE query.
func (f *FeatureFlag) MarkUpdated(actorID string) {
	now := time.Now().UTC()
	f.UpdatedAt = &now
	f.UpdatedByID = val.PtrStr(actorID)
}

// IsLive reports whether the flag can be on for any org at all: it is not
// deleted and its global kill-switch is enabled.
func (f *FeatureFlag) IsLive() bool {
	return f.DeletedAt == nil && f.Enabled
}

// EnabledForOrg resolves a live flag for one org given whether that org is in
// the flag's org list: in denylist mode (Inverse) a listed org is disabled and
// every other org enabled; in allowlist mode only listed orgs are enabled.
func (f *FeatureFlag) EnabledForOrg(listed bool) bool {
	if f.Inverse {
		return !listed
	}
	return listed
}

// DiffOrgIDs returns the org IDs to add (in desired but not current) and to
// remove (in current but not desired) so a flag's org membership matches
// desired exactly.
func DiffOrgIDs(current, desired []string) (toAdd, toRemove []string) {
	currentSet := make(map[string]struct{}, len(current))
	for _, id := range current {
		currentSet[id] = struct{}{}
	}
	desiredSet := make(map[string]struct{}, len(desired))
	for _, id := range desired {
		desiredSet[id] = struct{}{}
		if _, ok := currentSet[id]; !ok {
			toAdd = append(toAdd, id)
		}
	}
	for _, id := range current {
		if _, ok := desiredSet[id]; !ok {
			toRemove = append(toRemove, id)
		}
	}
	return toAdd, toRemove
}

// FeatureFlagOrg is an explicit per-org override for a feature flag.
type FeatureFlagOrg struct {
	ID            string
	CreatedAt     time.Time
	CreatedByID   *string
	FeatureFlagID string
	OrgID         string
}

// OrgOption is an organization shown in the flag-admin picker, with `Selected`
// indicating whether it is currently linked to the feature flag.
type OrgOption struct {
	ID       string
	Name     string
	Selected bool
}

// OrgItem is an organization linked to a feature flag (id + name only).
type OrgItem struct {
	ID   string
	Name string
}
