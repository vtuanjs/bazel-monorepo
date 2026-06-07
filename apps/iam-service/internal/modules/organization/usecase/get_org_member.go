package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
)

func (q *Query) GetOrgMember(ctx context.Context, orgID, memberID string) (*domain.OrgMember, error) {
	return q.repo.GetOrgMemberByID(ctx, orgID, memberID)
}
