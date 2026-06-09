package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *command) SetOrgConfig(ctx context.Context, input domain.SetOrgConfigInput) (*domain.OrgConfig, error) {
	input.CreatedByID = cserver.UserIDFromCtx(ctx)
	key, err := c.repo.GetConfigKeyByName(ctx, input.Key)
	if err != nil {
		return nil, err
	}
	return c.repo.UpsertOrgConfig(ctx, input, key.ID)
}
