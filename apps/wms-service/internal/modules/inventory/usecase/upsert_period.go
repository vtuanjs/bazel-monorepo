package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inventory/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

// UpsertInventoryPeriod writes (once per day) the closing-stock snapshot for one
// item+package+period. Re-running for the same period overwrites the snapshot.
// Driven by the daily inventory-period cron (wms-6.6).
func (c *Command) UpsertInventoryPeriod(ctx context.Context, in domain.UpsertInventoryPeriodInput) (*domain.InventoryPeriod, error) {
	actorID := cserver.UserIDFromCtx(ctx)
	period := domain.NewInventoryPeriod(in, actorID)
	return c.repo.UpsertInventoryPeriod(ctx, &period)
}
