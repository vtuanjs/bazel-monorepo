//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

// InboundOrderCommandPort is the write-path usecase surface. CreateInboundOrder
// has no proto RPC in this wave — it's called by the future OMS→WMS Kafka
// consumer (wms-6.1-consumer-oms) — but the method exists here now so that
// work doesn't need to revisit this module's wiring.
type InboundOrderCommandPort interface {
	CreateInboundOrder(ctx context.Context, in CreateInboundOrderInput) (*InboundOrderOutput, error)
	AcceptInboundOrder(ctx context.Context, id, orgID string, version int32) (*InboundOrderOutput, error)
	CancelInboundOrder(ctx context.Context, id, orgID string, version int32) (*InboundOrderOutput, error)
	CompleteInboundOrder(ctx context.Context, id, orgID string, version int32, qcStatus EQualityControl) (*InboundOrderOutput, error)
}

// InboundOrderQueryPort is the read-path usecase surface.
type InboundOrderQueryPort interface {
	GetInboundOrder(ctx context.Context, id, orgID string) (*InboundOrderOutput, error)
	GetInboundOrderDetail(ctx context.Context, id, orgID string) (*InboundOrderDetailOutput, error)
	ListInboundOrders(ctx context.Context, in ListInboundOrdersInput) ([]InboundOrderOutput, int32, error)
	CountInboundOrders(ctx context.Context, in ListInboundOrdersInput) (int32, error)
	// FilteringOptions returns the static (wms_status, source) enum value
	// lists callers may filter by.
	FilteringOptions(ctx context.Context) (wmsStatuses []string, sources []string)
}
