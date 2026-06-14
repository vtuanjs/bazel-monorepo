package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/libs/go/cserver"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain"
)

func (c *command) Create(ctx context.Context, in domain.CreateInput) (*domain.RoleOutput, error) {
	r := domain.New(in.Name, in.Group, in.Description, 1)
	actorID := cserver.UserIDFromCtx(ctx)
	r.CreatedByID = actorID
	r.UpdatedByID = actorID
	saved, err := c.roles.InsertRole(ctx, &r)
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(saved), nil
}
