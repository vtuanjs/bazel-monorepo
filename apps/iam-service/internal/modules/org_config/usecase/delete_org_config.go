package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
)

func (c *Command) DeleteOrgConfig(ctx context.Context, orgID, key string, deletedByID string) (*domain.OrgConfig, error) {
	return c.repo.SoftDeleteOrgConfig(ctx, orgID, key, deletedByID)
}
