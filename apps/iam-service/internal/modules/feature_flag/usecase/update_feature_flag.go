package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *command) UpdateFeatureFlag(ctx context.Context, input domain.UpdateFeatureFlagInput) (*domain.FeatureFlag, error) {
	input.UpdatedByID = cserver.UserIDFromCtx(ctx)
	return c.repo.Update(ctx, input)
}
