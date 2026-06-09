//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type FeatureFlagRepository interface {
	GetByID(ctx context.Context, id string) (*FeatureFlag, error)
	GetByName(ctx context.Context, name string) (*FeatureFlag, error)
	List(ctx context.Context, input ListFeatureFlagsInput) (*ListFeatureFlagsResult, error)
	Update(ctx context.Context, input UpdateFeatureFlagInput) (*FeatureFlag, error)
	AddOrgs(ctx context.Context, featureFlagID string, orgIDs []string, createdByID string) error
	RemoveOrgs(ctx context.Context, featureFlagID string, orgIDs []string) error
	ListOrgsByFlagID(ctx context.Context, featureFlagID string) ([]string, error)
	ExistsFeatureFlagOrg(ctx context.Context, featureFlagID, orgID string) (bool, error)
}
