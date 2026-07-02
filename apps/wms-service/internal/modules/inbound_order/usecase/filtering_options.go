package usecase

import (
	"context"

	inbounddb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inbound_order/repository/db"
)

// FilteringOptions returns the static set of wms_status/source enum values
// callers may filter ListInboundOrders/CountInboundOrders by. This is a
// simplification for this task's scope — it does not query the DB for
// distinct values actually in use.
func (q *query) FilteringOptions(_ context.Context) ([]string, []string) {
	statuses := inbounddb.AllWmsStatusInboundValues()
	sources := inbounddb.AllOrderSourceValues()

	wmsStatuses := make([]string, len(statuses))
	for i, s := range statuses {
		wmsStatuses[i] = string(s)
	}
	orderSources := make([]string, len(sources))
	for i, s := range sources {
		orderSources[i] = string(s)
	}
	return wmsStatuses, orderSources
}
