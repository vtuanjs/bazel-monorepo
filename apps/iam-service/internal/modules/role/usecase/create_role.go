package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain"
)

func (c *Command) Create(ctx context.Context, in domain.CreateInput) (*domain.RoleOutput, error) {
	if existing, _ := c.Roles.FindByName(ctx, in.Name); existing != nil {
		return nil, domain.ErrNameAlreadyExists
	}
	r := domain.New(in.Name, in.Description, in.Permissions)
	if err := c.Roles.Save(ctx, r); err != nil {
		return nil, err
	}
	return domain.ToOutput(r), nil
}
