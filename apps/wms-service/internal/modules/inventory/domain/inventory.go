package domain

import (
	"time"

	"github.com/shopspring/decimal"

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
