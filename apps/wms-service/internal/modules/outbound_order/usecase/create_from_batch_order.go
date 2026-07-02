package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/domain"
)

// CreateFromBatchOrder creates an outbound order carrying the denormalized
// batch_order_id/batch_order fields already on the table. The `batch_order`
// module (wms-4.2-batch-order) doesn't exist yet in this codebase — it's a
// later wave — so batch_order_id is accepted as an opaque string with no
// validation against a real batch_orders table; it's the caller's
// responsibility to pass one that exists once that module ships.
//
// This simply delegates to the same internal create-order path as
// CreateOutboundOrder, reusing CreateOutboundOrderInput (which already
// carries BatchOrderID/BatchOrder).
func (c *command) CreateFromBatchOrder(ctx context.Context, in domain.CreateOutboundOrderInput) (*domain.OutboundOrderOutput, error) {
	return c.CreateOutboundOrder(ctx, in)
}
