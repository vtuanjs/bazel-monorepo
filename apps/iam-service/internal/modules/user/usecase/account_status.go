package usecase

import (
	"context"
	"time"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *command) ActivateUser(ctx context.Context, id string) (*domain.UserOutput, error) {
	result, err := c.users.RetryUpdateUser(ctx, id, func(u *domain.User) error {
		u.Activate(cserver.UserIDFromCtx(ctx))
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(result), nil
}

func (c *command) BlockUser(ctx context.Context, id string) (*domain.UserOutput, error) {
	result, err := c.users.RetryUpdateUser(ctx, id, func(u *domain.User) error {
		u.Block(cserver.UserIDFromCtx(ctx))
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(result), nil
}

func (c *command) UnlockUser(ctx context.Context, id string) (*domain.UserOutput, error) {
	result, err := c.users.RetryUpdateUser(ctx, id, func(u *domain.User) error {
		u.Unlock(cserver.UserIDFromCtx(ctx))
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(result), nil
}

func (c *command) Delete(ctx context.Context, id string) error {
	_, err := c.users.RetryUpdateUser(ctx, id, func(u *domain.User) error {
		u.SoftDelete(cserver.UserIDFromCtx(ctx), time.Now().UTC())
		return nil
	})
	return err
}
