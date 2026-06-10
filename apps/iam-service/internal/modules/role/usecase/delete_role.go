package usecase

import (
	"context"
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *command) Delete(ctx context.Context, id string) error {
	r, err := c.roles.GetRoleByIDForCmd(ctx, id)
	if err != nil {
		return err
	}
	actorID := cserver.UserIDFromCtx(ctx)
	now := time.Now()
	r.DeletedAt = &now
	r.UpdatedByID = actorID
	_, err = c.roles.SaveRole(ctx, r)
	return err
}
