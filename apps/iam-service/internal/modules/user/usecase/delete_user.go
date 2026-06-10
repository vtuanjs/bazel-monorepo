package usecase

import (
	"context"
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *command) Delete(ctx context.Context, id string) error {
	u, err := c.users.GetUserByIDForCmd(ctx, id)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	u.DeletedAt = &now
	u.UpdatedByID = cserver.UserIDFromCtx(ctx)
	_, err = c.users.SaveUser(ctx, u)
	return err
}
