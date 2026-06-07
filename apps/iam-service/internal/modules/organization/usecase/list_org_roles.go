package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
)

func (q *Query) ListOrgRoles(ctx context.Context, input domain.ListOrgRolesInput) (*domain.ListOrgRolesResult, error) {
	return q.repo.ListOrgRoles(ctx, input)
}
