package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inventory/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

// CreateInventory creates a new stock-master row and its opening ledger entry,
// atomically. Only INBOUND_IN movements may create inventory (allowCreateInventory);
// any other type is rejected. Reused by the inbound module on receipt completion.
//
// Idempotency: the ledger entry is written first; a duplicate transaction_id makes
// the whole call a no-op (no inventory row is created).
func (c *Command) CreateInventory(ctx context.Context, in domain.CreateInventoryTransInput) (*domain.InventoryTrans, error) {
	if !in.Type.AllowCreateInventory() {
		return nil, errs.NewValidationError("INVENTORY_TRANS_TYPE_NOT_CREATABLE", "only INBOUND_IN can create inventory", nil)
	}
	actorID := cserver.UserIDFromCtx(ctx)

	var result *domain.InventoryTrans
	err := transaction.WithTx(ctx, c.db, func(txCtx context.Context) error {
		inv := domain.NewInventory(in, actorID)
		in.InventoryID = inv.ID

		trans := domain.NewInventoryTrans(in, actorID)
		saved, duplicate, err := c.writeLedger(txCtx, &trans)
		if err != nil {
			return err
		}
		if duplicate {
			result = saved
			return nil
		}

		if _, err := c.repo.InsertInventory(txCtx, &inv); err != nil {
			return err
		}
		result = saved
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
