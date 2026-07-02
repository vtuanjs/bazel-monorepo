package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inventory/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

// IncreaseInventory records a stock movement against an existing inventory row.
// It writes one signed ledger entry and, for the movement types that mutate the
// running balance (OUTBOUND_OUT, ADJUST_IN, ADJUST_OUT — allowIncreaseInventory),
// applies the signed delta to inventories.quantity, rejecting any result < 0.
// All other types only write the ledger row (the balance is reconstructed by
// summing the ledger). Reused by adjust/transfer/outbound/packing.
//
// The ledger entry is written first so the whole call is idempotent: a duplicate
// transaction_id is a no-op and the balance is left untouched.
func (c *Command) IncreaseInventory(ctx context.Context, in domain.CreateInventoryTransInput) (*domain.InventoryTrans, error) {
	if in.InventoryID == "" {
		return nil, errs.NewValidationError("INVENTORY_ID_REQUIRED", "inventory id is required", nil)
	}
	actorID := cserver.UserIDFromCtx(ctx)

	var result *domain.InventoryTrans
	err := transaction.WithTx(ctx, c.db, func(txCtx context.Context) error {
		trans := domain.NewInventoryTrans(in, actorID)

		// Non-balance-mutating types only write the (idempotent) ledger row.
		if !in.Type.AllowIncreaseInventory() {
			saved, _, err := c.writeLedger(txCtx, &trans)
			if err != nil {
				return err
			}
			result = saved
			return nil
		}

		// Balance-mutating types load+lock the parent and validate the resulting
		// balance *before* writing the ledger, so a genuine over-draw leaves no
		// ledger row at all. A duplicate transaction_id, however, is an idempotent
		// replay and must be swallowed even when the balance it would re-compute
		// is negative — otherwise a redelivered reducing movement that already
		// emptied the stock would spuriously fail the >= 0 check.
		inv, err := c.repo.GetInventoryByIDForUpdate(txCtx, in.InventoryID)
		if err != nil {
			return err
		}
		newQty := inv.Quantity.Add(trans.Quantity)
		if newQty.IsNegative() {
			exists, err := c.repo.InventoryTransExists(txCtx, in.OrgID, in.TransactionID)
			if err != nil {
				return err
			}
			if exists {
				// Idempotent replay of an already-applied movement: no-op.
				result = &trans
				return nil
			}
			return errs.NewValidationError("INVENTORY_BALANCE_NEGATIVE", "resulting inventory balance cannot be negative", nil)
		}

		saved, duplicate, err := c.writeLedger(txCtx, &trans)
		if err != nil {
			return err
		}
		if duplicate {
			// Idempotent replay: movement already applied; leave the balance alone.
			result = saved
			return nil
		}

		newVolume := addDecPtr(inv.Volume, trans.Volume)
		newWeight := addDecPtr(inv.Weight, trans.Weight)
		if _, err := c.repo.UpdateInventoryBalance(txCtx, in.InventoryID, newQty, newVolume, newWeight, actorID); err != nil {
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
