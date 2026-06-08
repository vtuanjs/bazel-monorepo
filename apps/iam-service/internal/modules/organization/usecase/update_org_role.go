package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *Command) UpdateOrgRole(ctx context.Context, input domain.UpdateOrgRoleInput) (*domain.OrgRole, error) {
	if _, err := c.repo.GetOrgRoleByIDForWrite(ctx, input.OrgID, input.RoleID); err != nil {
		return nil, err
	}
	input.UpdatedByID = cserver.UserIDFromCtx(ctx)
	return c.repo.UpdateOrgRole(ctx, input)
}
