//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

// ReportQueryPort is the read-path usecase surface. This module is
// read-only: it owns no tables and computes everything live over the
// existing inventory/inventory_trans tables, so there is no command port.
type ReportQueryPort interface {
	OnHand(ctx context.Context, f Filter) ([]OnHandOutput, int32, error)
	Summary(ctx context.Context, f Filter) ([]SummaryOutput, error)
	Transaction(ctx context.Context, f Filter) ([]TransactionOutput, int32, error)
	ExpiryDate(ctx context.Context, f Filter) ([]ExpiryDateOutput, int32, error)
	ItemHistory(ctx context.Context, f Filter) ([]TransactionOutput, int32, error)
	StockInOut(ctx context.Context, f Filter) ([]StockInOutOutput, error)
}
