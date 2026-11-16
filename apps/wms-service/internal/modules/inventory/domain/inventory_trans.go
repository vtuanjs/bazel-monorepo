package domain

import (
	"time"

	"github.com/shopspring/decimal"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
)

// EInventoryTransType is the movement type of a ledger entry. It drives the
// sign of the recorded delta and which stock-mutation rules apply.
type EInventoryTransType string

const (
	TransTransferIn  EInventoryTransType = "TRANSFER_IN"
	TransTransferOut EInventoryTransType = "TRANSFER_OUT"
	TransPick        EInventoryTransType = "PICK"
	TransPut         EInventoryTransType = "PUT"
	TransInboundIn   EInventoryTransType = "INBOUND_IN"
	TransInboundOut  EInventoryTransType = "INBOUND_OUT"
	TransPackingIn   EInventoryTransType = "PACKING_IN"
	TransPackingOut  EInventoryTransType = "PACKING_OUT"
	TransOutboundIn  EInventoryTransType = "OUTBOUND_IN"
	TransOutboundOut EInventoryTransType = "OUTBOUND_OUT"
	TransAdjustIn    EInventoryTransType = "ADJUST_IN"
	TransAdjustOut   EInventoryTransType = "ADJUST_OUT"
)

// negativeTransTypes are the movement types recorded as a negative delta.
var negativeTransTypes = map[EInventoryTransType]struct{}{
	TransPick:        {},
	TransTransferOut: {},
	TransAdjustOut:   {},
	TransInboundOut:  {},
	TransOutboundOut: {},
	TransPackingOut:  {},
}

// IsNegative reports whether this movement type reduces stock (negative delta).
func (t EInventoryTransType) IsNegative() bool {
	_, ok := negativeTransTypes[t]
	return ok
}

// AllowCreateInventory reports whether this movement type creates a brand-new
// inventories row. Only INBOUND_IN does.
func (t EInventoryTransType) AllowCreateInventory() bool {
	return t == TransInboundIn
}

// AllowIncreaseInventory reports whether this movement type mutates (`$inc`) the
// parent inventories.quantity balance. Only OUTBOUND_OUT, ADJUST_IN, ADJUST_OUT do.
func (t EInventoryTransType) AllowIncreaseInventory() bool {
	switch t {
	case TransOutboundOut, TransAdjustIn, TransAdjustOut:
		return true
	default:
		return false
	}
}

// signed returns v with the sign dictated by the movement type: negative for
// *_OUT / PICK types, positive (absolute) otherwise.
func (t EInventoryTransType) signed(v decimal.Decimal) decimal.Decimal {
	if t.IsNegative() {
		return v.Abs().Neg()
	}
	return v.Abs()
}

// InventoryTrans is one immutable ledger entry. Quantity/volume/weight are
// signed deltas whose sign is set by enrichInventoryTrans.
type InventoryTrans struct {
	ID                 string
	OrgID              string
	InventoryID        *string
	Weight             *decimal.Decimal
	Volume             *decimal.Decimal
	ItemReceivedDate   *time.Time
	BatchNo            *string
	CustomerID         *string
	CustomerCode       *string
	ItemCode           *string
	ItemPackageHU      []byte
	ItemProductionDate *time.Time
	ItemExpiryDate     *time.Time
	LocationID         *string
	LocationCode       *string
	Quantity           decimal.Decimal
	Type               EInventoryTransType
	RefID              *string
	RefCode            *string
	TransactionID      string
	Rfids              []string
	PickPackageHUID    *string
	PickQuantity       *decimal.Decimal
	LotNo              *string
	CreatedAt          time.Time
	UpdatedAt          time.Time
	DeletedAt          *time.Time
	Version            int32
	CreatedByID        *string
	UpdatedByID        *string
}

// CreateInventoryTransInput carries the caller-supplied fields for a ledger entry.
// Quantity/volume/weight are passed as unsigned business values; enrichInventoryTrans
// applies the sign from Type.
type CreateInventoryTransInput struct {
	OrgID              string
	InventoryID        string
	ItemCode           string
	ItemName           string
	ItemPackageHU      []byte
	CustomerID         string
	CustomerCode       string
	BatchNo            string
	LotNo              string
	ItemReceivedDate   *time.Time
	ItemProductionDate *time.Time
	ItemExpiryDate     *time.Time
	LocationID         string
	LocationCode       string
	Quantity           decimal.Decimal
	Volume             decimal.Decimal
	Weight             decimal.Decimal
	Type               EInventoryTransType
	RefID              string
	RefCode            string
	TransactionID      string
	Rfids              []string
	PickPackageHUID    string
	PickQuantity       decimal.Decimal
}

// ValidateForCreate rejects a movement that may not open a new stock-master
// row: only INBOUND_IN creates inventory.
func (in CreateInventoryTransInput) ValidateForCreate() error {
	if !in.Type.AllowCreateInventory() {
		return errs.NewValidationError("INVENTORY_TRANS_TYPE_NOT_CREATABLE", "only INBOUND_IN can create inventory", nil)
	}
	return nil
}

// ValidateForIncrease rejects a movement against an existing stock-master row
// that does not name the row it targets.
func (in CreateInventoryTransInput) ValidateForIncrease() error {
	if in.InventoryID == "" {
		return errs.NewValidationError("INVENTORY_ID_REQUIRED", "inventory id is required", nil)
	}
	return nil
}

// NewInventoryTrans builds a signed ledger entry from the input. It negates the
// quantity/volume/weight for *_OUT / PICK types (enrichInventoryTrans) and stamps
// identity + audit fields.
func NewInventoryTrans(in CreateInventoryTransInput, actorID string) InventoryTrans {
	now := time.Now().UTC()
	t := InventoryTrans{
		ID:                 idutil.Uuidv7(),
		OrgID:              in.OrgID,
		InventoryID:        strPtr(in.InventoryID),
		Weight:             decPtr(in.Type.signed(in.Weight)),
		Volume:             decPtr(in.Type.signed(in.Volume)),
		ItemReceivedDate:   in.ItemReceivedDate,
		BatchNo:            strPtr(in.BatchNo),
		CustomerID:         strPtr(in.CustomerID),
		CustomerCode:       strPtr(in.CustomerCode),
		ItemCode:           strPtr(in.ItemCode),
		ItemPackageHU:      in.ItemPackageHU,
		ItemProductionDate: in.ItemProductionDate,
		ItemExpiryDate:     in.ItemExpiryDate,
		LocationID:         strPtr(in.LocationID),
		LocationCode:       strPtr(in.LocationCode),
		Quantity:           in.Type.signed(in.Quantity),
		Type:               in.Type,
		RefID:              strPtr(in.RefID),
		RefCode:            strPtr(in.RefCode),
		TransactionID:      in.TransactionID,
		Rfids:              in.Rfids,
		PickPackageHUID:    strPtr(in.PickPackageHUID),
		LotNo:              strPtr(in.LotNo),
		CreatedAt:          now,
		UpdatedAt:          now,
		CreatedByID:        &actorID,
		UpdatedByID:        &actorID,
	}
	if !in.PickQuantity.IsZero() {
		t.PickQuantity = decPtr(in.PickQuantity)
	}
	return t
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func decPtr(d decimal.Decimal) *decimal.Decimal {
	return &d
}
