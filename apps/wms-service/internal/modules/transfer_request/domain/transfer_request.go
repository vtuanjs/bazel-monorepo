package domain

import (
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"

	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
)

// TransferRequest is the header of a stock transfer request.
type TransferRequest struct {
	ID          string
	OrgID       string
	Code        *string
	Remark      *string
	Items       []TransferRequestItem
	CreatedAt   time.Time
	UpdatedAt   time.Time
	CreatedByID *string
	UpdatedByID *string
	DeletedAt   *time.Time
	Version     int32
}

// TransferRequestItem is one line item of a stock transfer request. Each item
// moves stock from one location to another via a TRANSFER_OUT/TRANSFER_IN
// ledger entry pair (see the inventory module's IncreaseInventory). Unlike an
// adjustment, a transfer never changes the item's org-wide inventories.quantity.
type TransferRequestItem struct {
	ID                string
	OrgID             string
	TransferRequestID string
	Seq               int32
	ItemCode          *string
	Name              *string
	SKU               *string
	UOM               []byte
	PackageHU         []byte
	Quantity          *decimal.Decimal
	FromLocation      []byte
	ToLocation        []byte
	InventoryID       string
	Data              *string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	CreatedByID       *string
	UpdatedByID       *string
	DeletedAt         *time.Time
	Version           int32
}

// NewTransferRequest builds a fresh TransferRequest header aggregate.
// Version is DB-managed (DEFAULT 1 on insert) and read back from the row.
func NewTransferRequest(orgID, code string, remark *string, actorID string) TransferRequest {
	now := time.Now().UTC()
	return TransferRequest{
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

// NewTransferRequestItem builds a fresh TransferRequestItem aggregate from
// caller input, stamping the parent id, 1-based sequence, and audit fields.
func NewTransferRequestItem(orgID, transferRequestID string, seq int32, in CreateTransferRequestItemInput, actorID string) TransferRequestItem {
	now := time.Now().UTC()
	return TransferRequestItem{
		ID:                idutil.Uuidv7(),
		OrgID:             orgID,
		TransferRequestID: transferRequestID,
		Seq:               seq,
		ItemCode:          in.ItemCode,
		Name:              in.Name,
		SKU:               in.SKU,
		UOM:               in.UOM,
		PackageHU:         in.PackageHU,
		Quantity:          in.Quantity,
		FromLocation:      in.FromLocation,
		ToLocation:        in.ToLocation,
		InventoryID:       in.InventoryID,
		Data:              in.Data,
		CreatedAt:         now,
		UpdatedAt:         now,
		CreatedByID:       &actorID,
		UpdatedByID:       &actorID,
	}
}

// locationRef is the subset of a from_location/to_location JSON payload the
// ledger cares about.
type locationRef struct {
	ID   string `json:"id"`
	Code string `json:"code"`
}

// ParseLocation best-effort decodes a from_location/to_location JSON blob into
// its id/code fields. Malformed or empty input yields zero values rather than
// an error — the ledger write is not blocked by unparsable overflow metadata.
func ParseLocation(b []byte) (id, code string) {
	if len(b) == 0 {
		return "", ""
	}
	var loc locationRef
	if err := json.Unmarshal(b, &loc); err != nil {
		return "", ""
	}
	return loc.ID, loc.Code
}
