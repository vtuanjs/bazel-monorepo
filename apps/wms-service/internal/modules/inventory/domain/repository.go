//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import (
	"context"

	"github.com/shopspring/decimal"
)

// InventoryRepository is the write-path interface for the inventory ledger.
// All methods resolve the DB from context (a per-command transaction opened by
// the usecase), so the whole ledger mutation runs atomically.
type InventoryRepository interface {
	// GetInventoryByID loads a stock-master row by PK (deleted_at IS NULL);
	// returns a NotFound error when missing.
	GetInventoryByID(ctx context.Context, id string) (*Inventory, error)
	// GetInventoryByIDForUpdate loads and row-locks a stock-master row for the
	// increase path (SELECT ... FOR UPDATE).
	GetInventoryByIDForUpdate(ctx context.Context, id string) (*Inventory, error)
	// InsertInventory creates a new stock-master row.
	InsertInventory(ctx context.Context, inv *Inventory) (*Inventory, error)
	// UpdateInventoryBalance sets the absolute on-hand quantity/volume/weight of
	// an existing stock-master row (version-bumped).
	UpdateInventoryBalance(ctx context.Context, id string, quantity decimal.Decimal, volume, weight *decimal.Decimal, actorID string) (*Inventory, error)
	// InsertInventoryTrans writes one ledger entry. Idempotent on (org_id,
	// transaction_id): a duplicate is swallowed and returns (nil, nil).
	InsertInventoryTrans(ctx context.Context, trans *InventoryTrans) (*InventoryTrans, error)
	// InventoryTransExists reports whether a ledger entry with the given
	// idempotency key already exists (a pure read that writes nothing).
	InventoryTransExists(ctx context.Context, orgID, transactionID string) (bool, error)
	// UpsertInventoryPeriod writes/updates the daily snapshot for one item+period.
	UpsertInventoryPeriod(ctx context.Context, period *InventoryPeriod) (*InventoryPeriod, error)
}
