package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *Command) ActivateUser(ctx context.Context, id string) (*domain.UserOutput, error) {
	result, err := c.users.RetryUpdateUser(ctx, id, func(u *domain.User) error {
		u.Activate()
		u.MarkUpdated(cserver.UserIDFromCtx(ctx))
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(result), nil
}

func (c *Command) BlockUser(ctx context.Context, id string) (*domain.UserOutput, error) {
	result, err := c.users.RetryUpdateUser(ctx, id, func(u *domain.User) error {
		u.Block()
		u.MarkUpdated(cserver.UserIDFromCtx(ctx))
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(result), nil
}

func (c *Command) UnlockUser(ctx context.Context, id string) (*domain.UserOutput, error) {
	result, err := c.users.RetryUpdateUser(ctx, id, func(u *domain.User) error {
		u.Unlock()
		u.MarkUpdated(cserver.UserIDFromCtx(ctx))
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(result), nil
}

func (c *Command) Delete(ctx context.Context, id string) error {
	_, err := c.users.RetryUpdateUser(ctx, id, func(u *domain.User) error {
		u.SoftDelete()
		u.MarkUpdated(cserver.UserIDFromCtx(ctx))
		return nil
	})
	return err
}
