//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/domain"
)

type FeatureFlagCommandPort interface {
	UpdateFeatureFlag(ctx context.Context, input domain.UpdateFeatureFlagInput) (*domain.FeatureFlag, error)
	AddFeatureFlagOrgs(ctx context.Context, featureFlagID string, orgIDs []string, createdByID string) (*domain.FeatureFlag, error)
	RemoveFeatureFlagOrgs(ctx context.Context, featureFlagID string, orgIDs []string) (*domain.FeatureFlag, error)
}

type FeatureFlagQueryPort interface {
	GetFeatureFlag(ctx context.Context, id string) (*domain.FeatureFlag, error)
	ListFeatureFlags(ctx context.Context, input domain.ListFeatureFlagsInput) (*domain.ListFeatureFlagsResult, error)
	IsFeatureEnabled(ctx context.Context, name string, orgID string) (bool, error)
}

type Command struct {
	repo domain.Repository
}

func NewCommand(repo domain.Repository) *Command {
	return &Command{repo: repo}
}

type Query struct {
	repo domain.Repository
}

func NewQuery(repo domain.Repository) *Query {
	return &Query{repo: repo}
}
