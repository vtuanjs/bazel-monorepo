package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/domain"
)

func (c *Command) RemoveFeatureFlagOrgs(ctx context.Context, featureFlagID string, orgIDs []string) (*domain.FeatureFlag, error) {
	if err := c.repo.RemoveOrgs(ctx, featureFlagID, orgIDs); err != nil {
		return nil, err
	}
	return c.repo.GetByID(ctx, featureFlagID)
}
