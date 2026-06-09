//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type FeatureFlagRepository interface {
	GetByID(ctx context.Context, id string) (*FeatureFlag, error)
	Update(ctx context.Context, input UpdateFeatureFlagInput) (*FeatureFlag, error)
	AddOrgs(ctx context.Context, featureFlagID string, orgIDs []string, createdByID string) error
	RemoveOrgs(ctx context.Context, featureFlagID string, orgIDs []string) error
}
