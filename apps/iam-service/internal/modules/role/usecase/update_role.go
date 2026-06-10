package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/libs/go/cserver"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain"
)

func (c *command) Update(ctx context.Context, in domain.UpdateInput) (*domain.RoleOutput, error) {
	r, err := c.roles.GetRoleByIDForCmd(ctx, in.ID)
	if err != nil {
		return nil, err
	}
	r.Name = in.Name
	r.Description = in.Description
	r.UpdatedByID = cserver.UserIDFromCtx(ctx)
	saved, err := c.roles.SaveRole(ctx, r)
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(saved), nil
}
