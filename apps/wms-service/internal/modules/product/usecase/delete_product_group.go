package usecase

import (
	"context"
	"time"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/product/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *command) DeleteProductGroup(ctx context.Context, in domain.DeleteProductGroupInput) error {
	_, err := c.pgRepo.RetryUpdateProductGroup(ctx, in.ID, in.OrgID, func(pg *domain.ProductGroup) error {
		now := time.Now()
		pg.DeletedAt = &now
		pg.UpdatedByID = cserver.UserIDFromCtx(ctx)
		return nil
	})
	return err
}
