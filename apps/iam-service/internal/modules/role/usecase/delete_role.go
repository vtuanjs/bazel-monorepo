package usecase

import "context"

func (c *command) Delete(ctx context.Context, id string) error {
	if _, err := c.roles.GetByIDForWrite(ctx, id); err != nil {
		return err
	}
	return c.roles.Delete(ctx, id)
}
