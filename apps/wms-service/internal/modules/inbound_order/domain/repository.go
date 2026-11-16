//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

// InboundOrderRepository is the write/read-by-id path for inbound orders and
// their line items.
type InboundOrderRepository interface {
	// GetInboundOrderByID loads a header row by PK (deleted_at IS NULL);
	// returns a NotFound error when missing.
	GetInboundOrderByID(ctx context.Context, id, orgID string) (*InboundOrder, error)
	// InsertInboundOrder creates a new header row.
	InsertInboundOrder(ctx context.Context, o *InboundOrder) (*InboundOrder, error)
	// InsertInboundOrderItems inserts one row per item, preserving order.
	InsertInboundOrderItems(ctx context.Context, items []InboundOrderItem) ([]InboundOrderItem, error)
	// ListInboundOrderItemsByParent loads all line items for one header, ordered by seq.
	ListInboundOrderItemsByParent(ctx context.Context, orgID, inboundOrderID string) ([]InboundOrderItem, error)
	// RetryUpdateInboundOrder is a version-guarded (optimistic-lock) read-modify-write.
	// mutateFn mutates the loaded aggregate in place (e.g. status transitions);
	// returning an error aborts with no retry. A version mismatch on the CAS
	// write yields errs.NewConcurrentUpdateError, which WithTx retries (re-load + re-mutate).
	RetryUpdateInboundOrder(ctx context.Context, id, orgID string, mutateFn func(*InboundOrder) error) (*InboundOrder, error)
}
