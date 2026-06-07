package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
)

func (q *Query) ListOrgMembers(ctx context.Context, input domain.ListOrgMembersInput) (*domain.ListOrgMembersResult, error) {
	return q.repo.ListOrgMembers(ctx, input)
}
