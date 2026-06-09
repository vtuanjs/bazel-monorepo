package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
)

func (q *Query) GetOrgConfig(ctx context.Context, orgID, key string) (*domain.OrgConfig, error) {
	return q.repo.GetByOrgAndKey(ctx, orgID, key)
}
