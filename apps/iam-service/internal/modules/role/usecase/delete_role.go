package usecase

import (
	"context"
	"time"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *command) Delete(ctx context.Context, id string) error {
	_, err := c.roles.RetryUpdateRole(ctx, id, func(r *domain.Role) error {
		actorID := cserver.UserIDFromCtx(ctx)
		now := time.Now()
		r.DeletedAt = &now
		r.UpdatedByID = actorID
		return nil
	})
	return err
}
