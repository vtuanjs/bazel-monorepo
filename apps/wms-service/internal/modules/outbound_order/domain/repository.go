//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

// OutboundOrderRepository is the write/read-by-id path for outbound orders
// and their line items.
type OutboundOrderRepository interface {
	// GetOutboundOrderByID loads a header row by PK (deleted_at IS NULL);
	// returns a NotFound error when missing.
	GetOutboundOrderByID(ctx context.Context, id, orgID string) (*OutboundOrder, error)
	// InsertOutboundOrder creates a new header row.
	InsertOutboundOrder(ctx context.Context, o *OutboundOrder) (*OutboundOrder, error)
	// InsertOutboundOrderItems inserts one row per item, preserving order.
	InsertOutboundOrderItems(ctx context.Context, items []OutboundOrderItem) ([]OutboundOrderItem, error)
	// ListOutboundOrderItemsByParent loads all line items for one header, ordered by seq.
	ListOutboundOrderItemsByParent(ctx context.Context, orgID, outboundOrderID string) ([]OutboundOrderItem, error)
	// RetryUpdateOutboundOrder is a version-guarded (optimistic-lock) read-modify-write.
	// mutateFn mutates the loaded aggregate in place (e.g. status transitions);
	// returning an error aborts with no retry. A version mismatch on the CAS
	// write yields errs.NewConcurrentUpdateError, which WithTx retries (re-load + re-mutate).
	RetryUpdateOutboundOrder(ctx context.Context, id, orgID string, mutateFn func(*OutboundOrder) error) (*OutboundOrder, error)
}
