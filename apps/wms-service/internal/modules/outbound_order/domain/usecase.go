//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

// OutboundOrderCommandPort is the write-path usecase surface.
// CreateOutboundOrder has no plain RPC in this wave — it's called by a
// future OMS integration and by CreateFromBatchOrder — but the method exists
// here now so that future work doesn't need to revisit this module's wiring.
type OutboundOrderCommandPort interface {
	CreateOutboundOrder(ctx context.Context, in CreateOutboundOrderInput) (*OutboundOrderOutput, error)
	CreateFromBatchOrder(ctx context.Context, in CreateOutboundOrderInput) (*OutboundOrderOutput, error)
	AcceptOutboundOrder(ctx context.Context, id, orgID string, version int32) (*OutboundOrderOutput, error)
	CancelOutboundOrder(ctx context.Context, id, orgID string, version int32) (*OutboundOrderOutput, error)
}

// OutboundOrderQueryPort is the read-path usecase surface.
type OutboundOrderQueryPort interface {
	GetOutboundOrder(ctx context.Context, id, orgID string) (*OutboundOrderOutput, error)
	ListOutboundOrders(ctx context.Context, in ListOutboundOrdersInput) ([]OutboundOrderOutput, int32, error)
	CountOutboundOrders(ctx context.Context, in ListOutboundOrdersInput) (int32, error)
	// AllOutboundOrders returns an unpaginated (capped) list, same filters as
	// ListOutboundOrders minus pagination.
	AllOutboundOrders(ctx context.Context, in ListOutboundOrdersInput) ([]OutboundOrderOutput, error)
	// FilteringOptions returns the static (wms_status, source) enum value
	// lists callers may filter by.
	FilteringOptions(ctx context.Context) (wmsStatuses []string, sources []string)
	// ShippingCarriers returns the static third_party_logistic enum value list.
	ShippingCarriers(ctx context.Context) []string
}
