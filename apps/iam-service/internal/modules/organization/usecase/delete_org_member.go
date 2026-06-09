package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *command) DeleteOrgMember(ctx context.Context, orgID, memberID string) (*domain.OrgMember, error) {
	if _, err := c.repo.GetOrgMemberByIDForWrite(ctx, orgID, memberID); err != nil {
		return nil, err
	}
	return c.repo.SoftDeleteOrgMember(ctx, orgID, memberID, cserver.UserIDFromCtx(ctx))
}
