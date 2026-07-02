package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/domain"
	outbounddb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/repository/db"
)

// ListOutboundOrders returns a paginated, filtered list of outbound-order
// headers (no items — items are only loaded by GetOutboundOrder).
func (q *query) ListOutboundOrders(ctx context.Context, in domain.ListOutboundOrdersInput) ([]domain.OutboundOrderOutput, int32, error) {
	db := q.getDB(ctx)

	wmsStatus, source := filterEnums(in)

	total, err := q.q.CountOutboundOrders(ctx, db, outbounddb.CountOutboundOrdersParams{
		OrgID:     in.OrgID,
		Search:    in.Search,
		WmsStatus: wmsStatus,
		Source:    source,
	})
	if err != nil {
		return nil, 0, err
	}

	rows, err := q.q.ListOutboundOrders(ctx, db, outbounddb.ListOutboundOrdersParams{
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

	out := make([]domain.OutboundOrderOutput, len(rows))
	for i, row := range rows {
		out[i] = headerRowToOutput(row, nil)
	}
	return out, int32(total), nil
}

func filterEnums(in domain.ListOutboundOrdersInput) (*outbounddb.WmsStatusOutbound, *outbounddb.OrderSource) {
	var wmsStatus *outbounddb.WmsStatusOutbound
	if in.WMSStatus != nil {
		v := outbounddb.WmsStatusOutbound(*in.WMSStatus)
		wmsStatus = &v
	}
	var source *outbounddb.OrderSource
	if in.Source != nil {
		v := outbounddb.OrderSource(*in.Source)
		source = &v
	}
	return wmsStatus, source
}
