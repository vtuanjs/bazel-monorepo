package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inventory/domain"
	invdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inventory/repository/db"
)

// TransferRequestStock lists the stock-master rows (on-hand > 0) available to
// build a transfer request, paginated and filtered by item/customer.
func (q *Query) TransferRequestStock(ctx context.Context, in domain.ListStockInput) ([]domain.InventoryStockOutput, int32, error) {
	return q.listStock(ctx, in)
}

// AdjustRequestStock lists the stock-master rows (on-hand > 0) available to build
// an adjust request. Uses the same underlying stock query as transfer.
func (q *Query) AdjustRequestStock(ctx context.Context, in domain.ListStockInput) ([]domain.InventoryStockOutput, int32, error) {
	return q.listStock(ctx, in)
}

func (q *Query) listStock(ctx context.Context, in domain.ListStockInput) ([]domain.InventoryStockOutput, int32, error) {
	db := q.getDB(ctx)

	limit := in.Limit
	if limit <= 0 {
		limit = 20
	}
	page := in.Page
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * limit

	total, err := q.q.CountInventoryStock(ctx, db, invdb.CountInventoryStockParams{
		OrgID:      in.OrgID,
		ItemCode:   in.ItemCode,
		CustomerID: in.CustomerID,
	})
	if err != nil {
		return nil, 0, err
	}

	rows, err := q.q.ListInventoryStock(ctx, db, invdb.ListInventoryStockParams{
		OrgID:      in.OrgID,
		ItemCode:   in.ItemCode,
		CustomerID: in.CustomerID,
		LimitVal:   limit,
		OffsetVal:  offset,
	})
	if err != nil {
		return nil, 0, err
	}

	out := make([]domain.InventoryStockOutput, len(rows))
	for i, row := range rows {
		out[i] = stockRowToOutput(row)
	}
	return out, int32(total), nil
}
