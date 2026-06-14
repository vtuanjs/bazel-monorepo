package usecase

import (
	"context"
	"time"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *command) Delete(ctx context.Context, id string) error {
	_, err := c.users.RetryUpdateUser(ctx, id, func(u *domain.User) error {
		now := time.Now().UTC()
		u.DeletedAt = &now
		u.UpdatedByID = cserver.UserIDFromCtx(ctx)
		return nil
	})
	return err
}
