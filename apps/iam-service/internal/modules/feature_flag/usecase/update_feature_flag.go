package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func (c *command) UpdateFeatureFlag(ctx context.Context, input domain.UpdateFeatureFlagInput) (*domain.FeatureFlag, error) {
	ff, err := c.repo.GetFeatureFlagByIDForCmd(ctx, input.ID)
	if err != nil {
		return nil, err
	}
	ff.Description = val.PtrStr(input.Description)
	ff.Enabled = input.Enabled
	ff.OrgPercentage = int16(input.OrgPercentage)
	ff.UpdatedByID = val.PtrStr(cserver.UserIDFromCtx(ctx))
	return c.repo.SaveFeatureFlag(ctx, ff)
}
