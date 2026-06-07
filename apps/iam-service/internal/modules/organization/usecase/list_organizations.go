package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
)

func (q *Query) ListOrganizations(ctx context.Context, input domain.ListOrganizationsInput) (*domain.ListOrganizationsResult, error) {
	return q.repo.ListOrganizations(ctx, input)
}
