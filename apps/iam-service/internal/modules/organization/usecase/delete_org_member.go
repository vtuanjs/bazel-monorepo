package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
)

func (c *Command) DeleteOrgMember(ctx context.Context, orgID, memberID string, deletedByID string) (*domain.OrgMember, error) {
	return c.repo.SoftDeleteOrgMember(ctx, orgID, memberID, deletedByID)
}
