//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type FeatureFlagCommandPort interface {
	UpdateFeatureFlag(ctx context.Context, input UpdateFeatureFlagInput) (*FeatureFlag, error)
	AddFeatureFlagOrgs(ctx context.Context, featureFlagID string, orgIDs []string) (*FeatureFlag, error)
	RemoveFeatureFlagOrgs(ctx context.Context, featureFlagID string, orgIDs []string) (*FeatureFlag, error)
}

type FeatureFlagQueryPort interface {
	GetFeatureFlag(ctx context.Context, id string) (*FeatureFlag, error)
	GetFeatureFlagOrgIDs(ctx context.Context, featureFlagID string) ([]string, error)
	ListFeatureFlags(ctx context.Context, input ListFeatureFlagsInput) (*ListFeatureFlagsResult, error)
	ListOrgs(ctx context.Context, input ListOrgsInput) (*ListOrgsResult, error)
	IsFeatureEnabled(ctx context.Context, name string, orgID string) (bool, error)
	GetAllOrgsForFlag(ctx context.Context, featureFlagID string) (*GetAllOrgsForFlagResult, error)
}
