package domain

import "time"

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
