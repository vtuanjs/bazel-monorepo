package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *command) AddFeatureFlagOrgs(ctx context.Context, featureFlagID string, orgIDs []string) (*domain.FeatureFlag, error) {
	createdByID := cserver.UserIDFromCtx(ctx)
	if err := c.repo.AddOrgs(ctx, featureFlagID, orgIDs, createdByID); err != nil {
		return nil, err
	}
	return c.repo.GetFeatureFlagByIDForCmd(ctx, featureFlagID)
}
