package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inbound_order/domain"
	inbounddb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inbound_order/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

// GetInboundOrderDetail returns the inbound-order header plus its line items.
func (q *query) GetInboundOrderDetail(ctx context.Context, id, orgID string) (*domain.InboundOrderDetailOutput, error) {
	db := q.getDB(ctx)

	row, err := q.q.GetInboundOrderByID(ctx, db, inbounddb.GetInboundOrderByIDParams{ID: id, OrgID: orgID})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("INBOUND_ORDER_NOT_FOUND", "inbound order not found", nil)
	}

	itemRows, err := q.q.ListInboundOrderItemsByParent(ctx, db, inbounddb.ListInboundOrderItemsByParentParams{
		OrgID:          orgID,
		InboundOrderID: id,
	})
	if err != nil {
		return nil, err
	}

	items := make([]domain.InboundOrderItemOutput, len(itemRows))
	for i, ir := range itemRows {
		items[i] = itemRowToOutput(ir)
	}

	return &domain.InboundOrderDetailOutput{
		Header: headerRowToOutput(*row),
		Items:  items,
	}, nil
}
