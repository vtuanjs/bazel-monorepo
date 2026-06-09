package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *command) DeleteOrgConfig(ctx context.Context, orgID, key string) (*domain.OrgConfig, error) {
	return c.repo.SoftDeleteOrgConfig(ctx, orgID, key, cserver.UserIDFromCtx(ctx))
}
