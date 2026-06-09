package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
)

func (q *Query) ListOrgConfigs(ctx context.Context, input domain.ListOrgConfigsInput) (*domain.ListOrgConfigsResult, error) {
	return q.repo.ListOrgConfigs(ctx, input)
}
