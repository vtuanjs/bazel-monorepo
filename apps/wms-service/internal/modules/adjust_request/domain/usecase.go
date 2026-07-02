//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

// AdjustRequestCommandPort is the write-path usecase surface.
type AdjustRequestCommandPort interface {
	CreateAdjustRequest(ctx context.Context, in CreateAdjustRequestInput) (*AdjustRequestOutput, error)
}

// AdjustRequestQueryPort is the read-path usecase surface.
type AdjustRequestQueryPort interface {
	GetAdjustRequest(ctx context.Context, id, orgID string) (*AdjustRequestOutput, error)
	ListAdjustRequests(ctx context.Context, in ListAdjustRequestsInput) ([]AdjustRequestOutput, int32, error)
}
