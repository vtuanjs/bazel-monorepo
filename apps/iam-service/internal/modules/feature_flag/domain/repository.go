//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type FeatureFlagRepository interface {
	GetFeatureFlagByID(ctx context.Context, id string) (*FeatureFlag, error)
	RetryUpdateFeatureFlag(ctx context.Context, id string, mutateFn func(*FeatureFlag) error) (*FeatureFlag, error)
	ListOrgIDs(ctx context.Context, featureFlagID string) ([]string, error)
	AddOrgs(ctx context.Context, featureFlagID string, orgIDs []string, createdByID string) error
	RemoveOrgs(ctx context.Context, featureFlagID string, orgIDs []string) error
}
