package usecase

import (
	"context"
	"time"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/label/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *command) DeleteLabel(ctx context.Context, in domain.DeleteLabelInput) error {
	_, err := c.repo.RetryUpdateLabel(ctx, in.ID, in.OrgID, func(l *domain.Label) error {
		now := time.Now()
		l.DeletedAt = &now
		actorID := cserver.UserIDFromCtx(ctx)
		l.UpdatedByID = &actorID
		return nil
	})
	return err
}
