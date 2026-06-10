package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func (c *command) UpdateOrgRole(ctx context.Context, input domain.UpdateOrgRoleInput) (*domain.OrgRole, error) {
	role, err := c.repo.GetOrgRoleByIDForCmd(ctx, input.RoleID)
	if err != nil {
		return nil, err
	}
	role.Name = input.Name
	role.Description = val.PtrStr(input.Description)
	actorID := cserver.UserIDFromCtx(ctx)
	role.UpdatedByID = &actorID
	return c.repo.SaveOrgRole(ctx, role)
}
