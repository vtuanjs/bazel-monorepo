package usecase

import (
	"context"
	"time"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *command) Create(ctx context.Context, in domain.CreateInput) (*domain.RoleOutput, error) {
	r := domain.Create(in, cserver.UserIDFromCtx(ctx))
	saved, err := c.roles.InsertRole(ctx, &r)
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(saved), nil
}

func (c *command) Update(ctx context.Context, in domain.UpdateInput) (*domain.RoleOutput, error) {
	result, err := c.roles.RetryUpdateRole(ctx, in.ID, func(r *domain.Role) error {
		r.Update(in, cserver.UserIDFromCtx(ctx))
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(result), nil
}

func (c *command) Delete(ctx context.Context, id string) error {
	_, err := c.roles.RetryUpdateRole(ctx, id, func(r *domain.Role) error {
		r.SoftDelete(cserver.UserIDFromCtx(ctx), time.Now())
		return nil
	})
	return err
}
