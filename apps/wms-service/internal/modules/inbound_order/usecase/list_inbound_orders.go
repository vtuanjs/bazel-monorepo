package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inbound_order/domain"
	inbounddb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inbound_order/repository/db"
)

// ListInboundOrders returns a paginated, filtered list of inbound-order
// headers (no items — see GetInboundOrderDetail for a single order's items).
func (q *query) ListInboundOrders(ctx context.Context, in domain.ListInboundOrdersInput) ([]domain.InboundOrderOutput, int32, error) {
	db := q.getDB(ctx)

	var wmsStatus *inbounddb.WmsStatusInbound
	if in.WMSStatus != nil {
		v := inbounddb.WmsStatusInbound(*in.WMSStatus)
		wmsStatus = &v
	}
	var source *inbounddb.OrderSource
	if in.Source != nil {
		v := inbounddb.OrderSource(*in.Source)
		source = &v
	}

	total, err := q.q.CountInboundOrders(ctx, db, inbounddb.CountInboundOrdersParams{
		OrgID:     in.OrgID,
		Search:    in.Search,
		WmsStatus: wmsStatus,
		Source:    source,
	})
	if err != nil {
		return nil, 0, err
	}

	rows, err := q.q.ListInboundOrders(ctx, db, inbounddb.ListInboundOrdersParams{
		OrgID:     in.OrgID,
		Search:    in.Search,
		WmsStatus: wmsStatus,
		Source:    source,
		Lmt:       in.Limit,
		Off:       in.Offset,
	})
	if err != nil {
		return nil, 0, err
	}

	out := make([]domain.InboundOrderOutput, len(rows))
	for i, row := range rows {
		out[i] = headerRowToOutput(row)
	}
	return out, int32(total), nil
}
