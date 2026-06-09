package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain"
)

func (c *command) Create(ctx context.Context, in domain.CreateInput) (*domain.RoleOutput, error) {
	r := domain.New(in.Name, in.Group, in.Description)
	if err := c.roles.Save(ctx, r); err != nil {
		return nil, err
	}
	return domain.ToOutput(r), nil
}
