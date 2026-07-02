package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inbound_order/domain"
	inbounddb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inbound_order/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

// GetInboundOrder returns the inbound-order header only (no items) — the
// lightweight lookup used by list/detail-adjacent views.
func (q *query) GetInboundOrder(ctx context.Context, id, orgID string) (*domain.InboundOrderOutput, error) {
	db := q.getDB(ctx)

	row, err := q.q.GetInboundOrderByID(ctx, db, inbounddb.GetInboundOrderByIDParams{ID: id, OrgID: orgID})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("INBOUND_ORDER_NOT_FOUND", "inbound order not found", nil)
	}

	out := headerRowToOutput(*row)
	return &out, nil
}
