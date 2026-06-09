package usecase

import "context"

// Delete performs a soft delete of a user (sets deleted_at). Internal use only.
func (c *command) Delete(ctx context.Context, id string) error {
	return c.users.Delete(ctx, id)
}
