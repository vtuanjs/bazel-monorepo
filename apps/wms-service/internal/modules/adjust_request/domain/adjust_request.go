package domain

import (
	"time"

	"github.com/shopspring/decimal"

	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
)

// EAdjustType is the ledger movement direction for an adjustment line item.
// It mirrors (a subset of) the inventory module's inventory_trans_type enum.
type EAdjustType string

const (
	AdjustTypeIn  EAdjustType = "ADJUST_IN"
	AdjustTypeOut EAdjustType = "ADJUST_OUT"
)

// EAdjustReason is the business reason recorded against an adjustment line item.
type EAdjustReason string

const (
	ReasonGoodsNotFound  EAdjustReason = "GOODS_NOT_FOUND"
	ReasonSeriousDamage  EAdjustReason = "SERIOUS_DAMAGE"
	ReasonDataEntryError EAdjustReason = "DATA_ENTRY_ERROR"
	ReasonLiquidation    EAdjustReason = "LIQUIDATION"
	ReasonOther          EAdjustReason = "OTHER"
)

// AdjustRequest is the header of a stock adjustment request.
type AdjustRequest struct {
	ID          string
	OrgID       string
	Code        *string
	Remark      *string
	Items       []AdjustRequestItem
	CreatedAt   time.Time
	UpdatedAt   time.Time
	CreatedByID *string
	UpdatedByID *string
	DeletedAt   *time.Time
	Version     int32
}

// AdjustRequestItem is one line item of a stock adjustment request. Each item
// mutates exactly one existing inventory row via an ADJUST_IN/ADJUST_OUT
// ledger entry (see the inventory module's IncreaseInventory).
type AdjustRequestItem struct {
	ID               string
	OrgID            string
	AdjustRequestID  string
	Seq              int32
	Code             string
	Name             *string
	SKU              *string
	PackageHU        []byte
	Location         []byte
	SystemQuantity   *decimal.Decimal
	CBM              *decimal.Decimal
	AdjustType       EAdjustType
	AdjustQuantity   decimal.Decimal
	FinalQuantity    *decimal.Decimal
	Reason           EAdjustReason
	Remark           *string
	AdjustExpiryDate *time.Time
	InventoryID      string
	CreatedAt        time.Time
	UpdatedAt        time.Time
	CreatedByID      *string
	UpdatedByID      *string
	DeletedAt        *time.Time
	Version          int32
}

// NewAdjustRequest builds a fresh AdjustRequest header aggregate.
// Version is DB-managed (DEFAULT 1 on insert) and read back from the row.
func NewAdjustRequest(orgID, code string, remark *string, actorID string) AdjustRequest {
	now := time.Now().UTC()
	return AdjustRequest{
		ID:          idutil.Uuidv7(),
		OrgID:       orgID,
		Code:        &code,
		Remark:      remark,
		CreatedAt:   now,
		UpdatedAt:   now,
		CreatedByID: &actorID,
		UpdatedByID: &actorID,
	}
}

// NewAdjustRequestItem builds a fresh AdjustRequestItem aggregate from caller
// input, stamping the parent id, 1-based sequence, and audit fields.
func NewAdjustRequestItem(orgID, adjustRequestID string, seq int32, in CreateAdjustRequestItemInput, actorID string) AdjustRequestItem {
	now := time.Now().UTC()
	return AdjustRequestItem{
		ID:               idutil.Uuidv7(),
		OrgID:            orgID,
		AdjustRequestID:  adjustRequestID,
		Seq:              seq,
		Code:             in.Code,
		Name:             in.Name,
		SKU:              in.SKU,
		PackageHU:        in.PackageHU,
		Location:         in.Location,
		SystemQuantity:   in.SystemQuantity,
		CBM:              in.CBM,
		AdjustType:       in.AdjustType,
		AdjustQuantity:   in.AdjustQuantity,
		FinalQuantity:    in.FinalQuantity,
		Reason:           in.Reason,
		Remark:           in.Remark,
		AdjustExpiryDate: in.AdjustExpiryDate,
		InventoryID:      in.InventoryID,
		CreatedAt:        now,
		UpdatedAt:        now,
		CreatedByID:      &actorID,
		UpdatedByID:      &actorID,
	}
}
