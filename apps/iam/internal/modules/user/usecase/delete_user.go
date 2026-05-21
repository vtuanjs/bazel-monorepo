package usecase

import "context"

func (c *Command) Delete(ctx context.Context, id string) error {
	return c.Users.Delete(ctx, id)
}
