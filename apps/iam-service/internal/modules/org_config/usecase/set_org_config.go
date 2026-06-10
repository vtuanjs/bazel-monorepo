package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func (c *command) SetOrgConfig(ctx context.Context, input domain.SetOrgConfigInput) (*domain.OrgConfig, error) {
	key, err := c.repo.GetConfigKeyByName(ctx, input.Key)
	if err != nil {
		return nil, err
	}
	cfg := domain.NewOrgConfig(input, key.ID)
	actorID := cserver.UserIDFromCtx(ctx)
	cfg.CreatedByID = val.PtrStr(actorID)
	cfg.UpdatedByID = val.PtrStr(actorID)
	return c.repo.SaveOrgConfig(ctx, cfg)
}
