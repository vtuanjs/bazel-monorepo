package usecase

import (
	"context"
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/val"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
)

func (c *command) DeleteOrgConfig(ctx context.Context, orgID, key string) (*domain.OrgConfig, error) {
	cfg, err := c.repo.GetOrgConfigByKeyName(ctx, orgID, key)
	if err != nil {
		return nil, err
	}
	return c.repo.RetryUpdateOrgConfig(ctx, cfg.ID, func(c *domain.OrgConfig) error {
		now := time.Now().UTC()
		c.DeletedAt = &now
		c.UpdatedByID = val.PtrStr(cserver.UserIDFromCtx(ctx))
		c.KeyName = key
		return nil
	})
}
