package usecase

import (
	"context"
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/val"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
)

func (c *command) DeleteOrgConfig(ctx context.Context, orgID, key string) (*domain.OrgConfig, error) {
	cfg, err := c.repo.GetOrgConfigByKeyNameForCmd(ctx, orgID, key)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	cfg.DeletedAt = &now
	cfg.UpdatedByID = val.PtrStr(cserver.UserIDFromCtx(ctx))
	return c.repo.SaveOrgConfig(ctx, *cfg)
}
