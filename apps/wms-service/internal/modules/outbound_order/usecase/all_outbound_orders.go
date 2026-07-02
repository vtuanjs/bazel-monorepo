package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/domain"
	outbounddb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/repository/db"
)

// allOutboundOrdersLimit caps the unpaginated AllOutboundOrders list — any
// authenticated caller may use it (no fine-grained permission), so it must
// not be allowed to pull an unbounded result set.
const allOutboundOrdersLimit = 500

// AllOutboundOrders returns an unpaginated (capped) list of outbound-order
// headers using the same filters as ListOutboundOrders minus pagination —
// it delegates to the same query with a large fixed limit.
func (q *query) AllOutboundOrders(ctx context.Context, in domain.ListOutboundOrdersInput) ([]domain.OutboundOrderOutput, error) {
	db := q.getDB(ctx)

	wmsStatus, source := filterEnums(in)

	rows, err := q.q.ListOutboundOrders(ctx, db, outbounddb.ListOutboundOrdersParams{
		OrgID:     in.OrgID,
		Search:    in.Search,
		WmsStatus: wmsStatus,
		Source:    source,
		Lmt:       allOutboundOrdersLimit,
		Off:       0,
	})
	if err != nil {
		return nil, err
	}

	out := make([]domain.OutboundOrderOutput, len(rows))
	for i, row := range rows {
		out[i] = headerRowToOutput(row, nil)
	}
	return out, nil
}
