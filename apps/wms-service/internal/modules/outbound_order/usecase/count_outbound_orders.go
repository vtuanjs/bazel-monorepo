package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/domain"
	outbounddb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/repository/db"
)

// CountOutboundOrders returns the total count of outbound orders matching
// the given filter, applying the same WHERE clauses as ListOutboundOrders.
func (q *query) CountOutboundOrders(ctx context.Context, in domain.ListOutboundOrdersInput) (int32, error) {
	db := q.getDB(ctx)

	wmsStatus, source := filterEnums(in)

	total, err := q.q.CountOutboundOrders(ctx, db, outbounddb.CountOutboundOrdersParams{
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
