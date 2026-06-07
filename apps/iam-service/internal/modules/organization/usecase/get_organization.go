package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
)

func (q *Query) GetOrganization(ctx context.Context, id string) (*domain.Organization, error) {
	return q.repo.GetOrganizationByID(ctx, id)
}
