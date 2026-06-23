package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
	ocdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func (c *command) SetOrgConfig(ctx context.Context, input domain.SetOrgConfigInput) (*domain.OrgConfig, error) {
	key, err := c.q.GetConfigKeyByName(ctx, c.getDB(ctx), ocdb.GetConfigKeyByNameParams{Name: input.KeyID})
	if err != nil {
		return nil, err
	}
	if key == nil {
		return nil, errs.NewNotFoundError("CONFIG_KEY_NOT_FOUND", "config key not found", nil)
	}
	actorID := cserver.UserIDFromCtx(ctx)
	cfg := domain.NewOrgConfig(domain.SetOrgConfigInput{OrgID: input.OrgID, KeyID: key.ID, Value: input.Value})
	cfg.KeyName = key.Name
	cfg.CreatedByID = val.PtrStr(actorID)
	cfg.UpdatedByID = val.PtrStr(actorID)
	return c.repo.SaveOrgConfig(ctx, cfg)
}
