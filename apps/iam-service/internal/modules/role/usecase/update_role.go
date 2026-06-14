package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/libs/go/cserver"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain"
)

func (c *command) Update(ctx context.Context, in domain.UpdateInput) (*domain.RoleOutput, error) {
	result, err := c.roles.RetryUpdateRole(ctx, in.ID, func(r *domain.Role) error {
		r.Name = in.Name
		r.Description = in.Description
		r.UpdatedByID = cserver.UserIDFromCtx(ctx)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(result), nil
}
