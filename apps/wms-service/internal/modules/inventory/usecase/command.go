package usecase

import (
	"context"
	"log/slog"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inventory/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

// CreateInventory creates a new stock-master row and its opening ledger entry,
// atomically. Only INBOUND_IN movements may create inventory (allowCreateInventory);
// any other type is rejected. Reused by the inbound module on receipt completion.
//
// Idempotency: the ledger entry is written first; a duplicate transaction_id makes
// the whole call a no-op (no inventory row is created).
func (c *Command) CreateInventory(ctx context.Context, in domain.CreateInventoryTransInput) (*domain.InventoryTrans, error) {
	if err := in.ValidateForCreate(); err != nil {
		return nil, err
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
	if err := in.ValidateForIncrease(); err != nil {
		return nil, err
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
		if applyErr := inv.ApplyMovement(trans); applyErr != nil {
			exists, err := c.repo.InventoryTransExists(txCtx, in.OrgID, in.TransactionID)
			if err != nil {
				return err
			}
			if exists {
				// Idempotent replay of an already-applied movement: no-op.
				result = &trans
				return nil
			}
			return applyErr
		}
		inv.MarkUpdated(actorID)

		saved, duplicate, err := c.writeLedger(txCtx, &trans)
		if err != nil {
			return err
		}
		if duplicate {
			// Idempotent replay: movement already applied; leave the balance alone.
			result = saved
			return nil
		}

		if _, err := c.repo.UpdateInventoryBalance(txCtx, in.InventoryID, inv.Quantity, inv.Volume, inv.Weight, actorID); err != nil {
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

// UpsertInventoryPeriod writes (once per day) the closing-stock snapshot for one
// item+package+period. Re-running for the same period overwrites the snapshot.
// Driven by the daily inventory-period cron (wms-6.6).
func (c *Command) UpsertInventoryPeriod(ctx context.Context, in domain.UpsertInventoryPeriodInput) (*domain.InventoryPeriod, error) {
	actorID := cserver.UserIDFromCtx(ctx)
	period := domain.NewInventoryPeriod(in, actorID)
	return c.repo.UpsertInventoryPeriod(ctx, &period)
}
