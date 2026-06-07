package domain

import "time"

// FeatureFlag represents a feature flag entry.
type FeatureFlag struct {
	ID            string
	CreatedAt     time.Time
	UpdatedAt     *time.Time
	DeletedAt     *time.Time
	Version       int
	CreatedByID   *string
	UpdatedByID   *string
	Name          string
	Description   *string
	Enabled       bool
	OrgPercentage int16
}

// FeatureFlagOrg is an explicit per-org override for a feature flag.
type FeatureFlagOrg struct {
	ID            string
	CreatedAt     time.Time
	CreatedByID   *string
	FeatureFlagID string
	OrgID         string
}

// ── Input DTOs ────────────────────────────────────────────────────

type UpdateFeatureFlagInput struct {
	ID            string
	Description   string
	Enabled       bool
	OrgPercentage int32
	UpdatedByID   string
}

type ListFeatureFlagsInput struct {
	Skip  int
	Limit int
}

type ListFeatureFlagsResult struct {
	Items []FeatureFlag
	Total int
}
