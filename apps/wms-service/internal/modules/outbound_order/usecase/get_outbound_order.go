package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/domain"
	outbounddb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

// GetOutboundOrder returns the outbound-order header with its line items —
// this proto has no separate "Detail" RPC (unlike inbound_order).
func (q *query) GetOutboundOrder(ctx context.Context, id, orgID string) (*domain.OutboundOrderOutput, error) {
	db := q.getDB(ctx)

	row, err := q.q.GetOutboundOrderByID(ctx, db, outbounddb.GetOutboundOrderByIDParams{ID: id, OrgID: orgID})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("OUTBOUND_ORDER_NOT_FOUND", "outbound order not found", nil)
	}

	itemRows, err := q.q.ListOutboundOrderItemsByParent(ctx, db, outbounddb.ListOutboundOrderItemsByParentParams{
		OrgID:           orgID,
		OutboundOrderID: id,
	})
	if err != nil {
		return nil, err
	}
	items := make([]domain.OutboundOrderItemOutput, len(itemRows))
	for i, ir := range itemRows {
		items[i] = itemRowToOutput(ir)
	}

	out := headerRowToOutput(*row, items)
	return &out, nil
}
