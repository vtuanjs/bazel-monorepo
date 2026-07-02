package usecase

import (
	"context"
	"log/slog"

	"github.com/shopspring/decimal"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inventory/domain"
)

// writeLedger inserts one immutable ledger entry. The insert is idempotent on
// (org_id, transaction_id): a duplicate returns (nil) from the repo, which we
// swallow (log, don't throw) and report to the caller via the second return
// value so it can skip the accompanying balance mutation.
//
// TODO(wms-1.6): once warehouse_locations gains an items JSONB column, update the
// location item map here inside the same transaction (UpdateLocationItemCommand).
func (c *Command) writeLedger(ctx context.Context, trans *domain.InventoryTrans) (saved *domain.InventoryTrans, duplicate bool, err error) {
	saved, err = c.repo.InsertInventoryTrans(ctx, trans)
	if err != nil {
		return nil, false, err
	}
	if saved == nil {
		slog.InfoContext(ctx, "inventory ledger: duplicate transaction_id swallowed",
			"transaction_id", trans.TransactionID, "type", string(trans.Type))
		return trans, true, nil
	}
	return saved, false, nil
}

// addDecPtr returns base + delta, treating nil pointers as zero.
func addDecPtr(base, delta *decimal.Decimal) *decimal.Decimal {
	b := decimal.Zero
	if base != nil {
		b = *base
	}
	d := decimal.Zero
	if delta != nil {
		d = *delta
	}
	r := b.Add(d)
	return &r
}
