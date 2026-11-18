package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *Command) Create(ctx context.Context, in domain.CreateInput) (*domain.RoleOutput, error) {
	r := domain.Create(in, cserver.UserIDFromCtx(ctx))
	saved, err := c.roles.InsertRole(ctx, &r)
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(saved), nil
}

func (c *Command) Update(ctx context.Context, in domain.UpdateInput) (*domain.RoleOutput, error) {
	result, err := c.roles.RetryUpdateRole(ctx, in.ID, func(r *domain.Role) error {
		r.Update(in)
		r.MarkUpdated(cserver.UserIDFromCtx(ctx))
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(result), nil
}

func (c *Command) Delete(ctx context.Context, id string) error {
	_, err := c.roles.RetryUpdateRole(ctx, id, func(r *domain.Role) error {
		r.SoftDelete()
		r.MarkUpdated(cserver.UserIDFromCtx(ctx))
		return nil
	})
	return err
}
