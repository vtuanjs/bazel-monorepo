//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type FeatureFlagRepository interface {
	GetFeatureFlagByIDForCmd(ctx context.Context, id string) (*FeatureFlag, error)
	SaveFeatureFlag(ctx context.Context, r *FeatureFlag) (*FeatureFlag, error)
	AddOrgs(ctx context.Context, featureFlagID string, orgIDs []string, createdByID string) error
	RemoveOrgs(ctx context.Context, featureFlagID string, orgIDs []string) error
}
