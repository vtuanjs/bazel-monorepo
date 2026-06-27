package usecase

import (
	"context"
	"time"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/point/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *Command) DeletePoint(ctx context.Context, in domain.DeletePointInput) error {
	actorID := cserver.UserIDFromCtx(ctx)
	_, err := c.repo.RetryUpdatePoint(ctx, in.ID, in.OrgID, func(p *domain.Point) error {
		now := time.Now()
		p.DeletedAt = &now
		p.UpdatedByID = &actorID
		return nil
	})
	return err
}
