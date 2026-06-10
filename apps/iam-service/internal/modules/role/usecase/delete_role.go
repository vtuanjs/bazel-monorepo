package usecase

import (
	"context"
	"time"
)

func (c *command) Delete(ctx context.Context, id string) error {
	r, err := c.roles.GetRoleByIDForCmd(ctx, id)
	if err != nil {
		return err
	}
	now := time.Now()
	r.DeletedAt = &now
	_, err = c.roles.SaveRole(ctx, r)
	return err
}
