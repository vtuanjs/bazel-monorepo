//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

// TransferRequestRepository is the write/read-by-id path for transfer requests
// and their line items.
type TransferRequestRepository interface {
	// GetTransferRequestByID loads a header row by PK (deleted_at IS NULL);
	// returns a NotFound error when missing.
	GetTransferRequestByID(ctx context.Context, id, orgID string) (*TransferRequest, error)
	// InsertTransferRequest creates a new header row.
	InsertTransferRequest(ctx context.Context, tr *TransferRequest) (*TransferRequest, error)
	// InsertTransferRequestItems inserts one row per item, preserving order.
	InsertTransferRequestItems(ctx context.Context, items []TransferRequestItem) ([]TransferRequestItem, error)
	// ListTransferRequestItemsByParent loads all line items for one header, ordered by seq.
	ListTransferRequestItemsByParent(ctx context.Context, orgID, transferRequestID string) ([]TransferRequestItem, error)
}
