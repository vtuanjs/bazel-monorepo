//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

// TransferRequestCommandPort is the write-path usecase surface.
type TransferRequestCommandPort interface {
	CreateTransferRequest(ctx context.Context, in CreateTransferRequestInput) (*TransferRequestOutput, error)
}

// TransferRequestQueryPort is the read-path usecase surface.
type TransferRequestQueryPort interface {
	GetTransferRequest(ctx context.Context, id, orgID string) (*TransferRequestOutput, error)
	ListTransferRequests(ctx context.Context, in ListTransferRequestsInput) ([]TransferRequestOutput, int32, error)
}
