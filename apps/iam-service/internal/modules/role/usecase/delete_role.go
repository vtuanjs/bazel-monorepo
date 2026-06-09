package usecase

import "context"

func (c *command) Delete(ctx context.Context, id string) error {
	return c.roles.Delete(ctx, id)
}
