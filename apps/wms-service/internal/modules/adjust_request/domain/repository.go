//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

// AdjustRequestRepository is the write/read-by-id path for adjust requests and
// their line items.
type AdjustRequestRepository interface {
	// GetAdjustRequestByID loads a header row by PK (deleted_at IS NULL);
	// returns a NotFound error when missing.
	GetAdjustRequestByID(ctx context.Context, id, orgID string) (*AdjustRequest, error)
	// InsertAdjustRequest creates a new header row.
	InsertAdjustRequest(ctx context.Context, ar *AdjustRequest) (*AdjustRequest, error)
	// InsertAdjustRequestItems inserts one row per item, preserving order.
	InsertAdjustRequestItems(ctx context.Context, items []AdjustRequestItem) ([]AdjustRequestItem, error)
	// ListAdjustRequestItemsByParent loads all line items for one header, ordered by seq.
	ListAdjustRequestItemsByParent(ctx context.Context, orgID, adjustRequestID string) ([]AdjustRequestItem, error)
}
