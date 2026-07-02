package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inbound_order/domain"
	inbounddb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inbound_order/repository/db"
)

// CountInboundOrders returns the total count of inbound orders matching the
// given filter, applying the same WHERE clauses as ListInboundOrders.
func (q *query) CountInboundOrders(ctx context.Context, in domain.ListInboundOrdersInput) (int32, error) {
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
		return 0, err
	}
	return int32(total), nil
}
