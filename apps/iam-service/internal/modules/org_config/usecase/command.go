package usecase

import (
	"context"
	"time"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
	ocdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func (c *command) SetOrgConfig(ctx context.Context, input domain.SetOrgConfigInput) (*domain.OrgConfig, error) {
	key, err := c.q.GetConfigKeyByName(ctx, c.getDB(ctx), ocdb.GetConfigKeyByNameParams{Name: input.KeyID})
	if err != nil {
		return nil, err
	}
	if key == nil {
		return nil, errs.NewNotFoundError("CONFIG_KEY_NOT_FOUND", "config key not found", nil)
	}
	cfg := domain.SetOrgConfig(input.OrgID, domain.ConfigKey{ID: key.ID, Name: key.Name}, input.Value, cserver.UserIDFromCtx(ctx))
	return c.repo.SaveOrgConfig(ctx, cfg)
}

func (c *command) DeleteOrgConfig(ctx context.Context, orgID, key string) (*domain.OrgConfig, error) {
	row, err := c.q.GetOrgConfigByKeyName(ctx, c.getDB(ctx), ocdb.GetOrgConfigByKeyNameParams{OrgID: orgID, Name: key})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ORG_CONFIG_NOT_FOUND", "org config not found", nil)
	}
	keyName := row.KeyName
	return c.repo.RetryUpdateOrgConfig(ctx, row.ID, func(c *domain.OrgConfig) error {
		c.SoftDelete(cserver.UserIDFromCtx(ctx), time.Now().UTC())
		// Rehydrate the denormalized key name: the by-ID load has no JOIN.
		c.KeyName = keyName
		return nil
	})
}
