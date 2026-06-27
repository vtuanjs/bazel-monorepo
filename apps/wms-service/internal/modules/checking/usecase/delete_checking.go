package usecase

import (
	"context"
	"time"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/checking/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *Command) DeleteChecking(ctx context.Context, in domain.DeleteCheckingInput) error {
	_, err := c.repo.RetryUpdateChecking(ctx, in.ID, in.OrgID, func(ch *domain.Checking) error {
		now := time.Now()
		ch.DeletedAt = &now
		ch.UpdatedByID = cserver.UserIDFromCtx(ctx)
		return nil
	})
	return err
}
