package domain

import (
	"time"

	"github.com/shopspring/decimal"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
)

// Inventory is the current stock-balance master: one row per distinct stock
// unit (item + package + lot/batch + received/expiry). Quantity is the running
// on-hand balance, mutated by ledger commands and enforced >= 0.
type Inventory struct {
	ID                 string
	OrgID              string
	ItemReceivedDate   *time.Time
	BatchNo            *string
	CustomerID         *string
	CustomerCode       *string
	ItemCode           *string
	ItemPackageHU      []byte
	ItemName           *string
	ItemProductionDate *time.Time
	ItemExpiryDate     *time.Time
	Quantity           decimal.Decimal
	RefID              *string
	RefCode            *string
	LotNo              *string
	Volume             *decimal.Decimal
	Weight             *decimal.Decimal
	CreatedAt          time.Time
	UpdatedAt          time.Time
	DeletedAt          *time.Time
	Version            int32
	CreatedByID        *string
	UpdatedByID        *string
}

// NewInventory builds a fresh stock-master row from a ledger input. When the
// caller supplies an id it is honoured, otherwise a UUID v7 is generated.
// Version is DB-managed and read back from the row.
func NewInventory(in CreateInventoryTransInput, actorID string) Inventory {
	now := time.Now().UTC()
	id := in.InventoryID
	if id == "" {
		id = idutil.Uuidv7()
	}
	inv := Inventory{
		ID:                 id,
		OrgID:              in.OrgID,
		ItemReceivedDate:   in.ItemReceivedDate,
		BatchNo:            strPtr(in.BatchNo),
		CustomerID:         strPtr(in.CustomerID),
		CustomerCode:       strPtr(in.CustomerCode),
		ItemCode:           strPtr(in.ItemCode),
		ItemPackageHU:      in.ItemPackageHU,
		ItemName:           strPtr(in.ItemName),
		ItemProductionDate: in.ItemProductionDate,
		ItemExpiryDate:     in.ItemExpiryDate,
		Quantity:           in.Quantity.Abs(),
		RefID:              strPtr(in.RefID),
		RefCode:            strPtr(in.RefCode),
		LotNo:              strPtr(in.LotNo),
		Volume:             decPtr(in.Volume.Abs()),
		Weight:             decPtr(in.Weight.Abs()),
		CreatedAt:          now,
		UpdatedAt:          now,
		CreatedByID:        &actorID,
		UpdatedByID:        &actorID,
	}
	return inv
}

// ApplyMovement applies a signed ledger movement to the running balance:
// quantity/volume/weight grow by the movement's (already signed) deltas and the
// actor is recorded. A movement that would leave the on-hand quantity below
// zero is rejected and the balance is left untouched.
func (inv *Inventory) ApplyMovement(trans InventoryTrans) error {
	newQty := inv.Quantity.Add(trans.Quantity)
	if newQty.IsNegative() {
		return errs.NewValidationError("INVENTORY_BALANCE_NEGATIVE", "resulting inventory balance cannot be negative", nil)
	}
	inv.Quantity = newQty
	inv.Volume = addDecPtr(inv.Volume, trans.Volume)
	inv.Weight = addDecPtr(inv.Weight, trans.Weight)
	return nil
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

// MarkUpdated stamps the audit fields for a mutation made by actorID. Call it
// alongside every state-change method; version is bumped by the repository.
func (inv *Inventory) MarkUpdated(actorID string) {
	inv.UpdatedAt = time.Now().UTC()
	inv.UpdatedByID = &actorID
}
