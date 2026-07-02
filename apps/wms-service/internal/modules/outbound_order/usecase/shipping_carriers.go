package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/domain"
)

// ShippingCarriers returns the static third_party_logistic enum value list —
// no distinct-values-in-use query, same simplification as FilteringOptions.
// This enum isn't referenced by any table column (yet), so sqlc never
// generates a Go type for it — the values live in domain instead.
func (q *query) ShippingCarriers(_ context.Context) []string {
	carriers := domain.AllThirdPartyLogisticValues()
	out := make([]string, len(carriers))
	for i, c := range carriers {
		out[i] = string(c)
	}
	return out
}
