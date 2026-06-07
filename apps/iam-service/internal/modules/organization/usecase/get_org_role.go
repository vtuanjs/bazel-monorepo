package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
)

func (q *Query) GetOrgRole(ctx context.Context, orgID, roleID string) (*domain.OrgRole, error) {
	return q.repo.GetOrgRoleByID(ctx, orgID, roleID)
}
