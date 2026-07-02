package domain

import (
	"time"

	"github.com/shopspring/decimal"

	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

// CreateTransferRequestItemInput carries the caller-supplied fields for one
// line item of a stock transfer request.
type CreateTransferRequestItemInput struct {
	ItemCode     *string
	Name         *string
	SKU          *string
	UOM          []byte
	PackageHU    []byte
	Quantity     *decimal.Decimal
	FromLocation []byte
	ToLocation   []byte
	InventoryID  string
	Data         *string
}

// CreateTransferRequestInput carries the caller-supplied fields for a new
// transfer request and its line items.
type CreateTransferRequestInput struct {
	OrgID  string
	Remark *string
	Items  []CreateTransferRequestItemInput
}

// ListTransferRequestsInput narrows a paginated transfer-request list.
type ListTransferRequestsInput struct {
	OrgID  string
	Limit  int32
	Offset int32
}

// TransferRequestItemOutput is the flattened, presentation-ready shape of one
// transfer line item.
type TransferRequestItemOutput struct {
	ID                string
	OrgID             string
	TransferRequestID string
	Seq               int32
	ItemCode          string
	Name              string
	SKU               string
	UOM               []byte
	PackageHU         []byte
	Quantity          float64
	FromLocation      []byte
	ToLocation        []byte
	InventoryID       string
	Data              string
}

// TransferRequestOutput is the flattened, presentation-ready shape of a
// transfer request header plus its line items.
type TransferRequestOutput struct {
	ID        string
	OrgID     string
	Code      string
	Remark    string
	Items     []TransferRequestItemOutput
	CreatedAt time.Time
	UpdatedAt time.Time
}

// ToOutput builds the flattened output from a domain aggregate (used by the
// command path, which already holds domain types in memory after Create).
func ToOutput(tr *TransferRequest) *TransferRequestOutput {
	if tr == nil {
		return nil
	}
	items := make([]TransferRequestItemOutput, len(tr.Items))
	for i, it := range tr.Items {
		items[i] = itemToOutput(it)
	}
	return &TransferRequestOutput{
		ID:        tr.ID,
		OrgID:     tr.OrgID,
		Code:      val.DerefStr(tr.Code),
		Remark:    val.DerefStr(tr.Remark),
		Items:     items,
		CreatedAt: tr.CreatedAt,
		UpdatedAt: tr.UpdatedAt,
	}
}

func itemToOutput(it TransferRequestItem) TransferRequestItemOutput {
	var qty float64
	if it.Quantity != nil {
		qty = it.Quantity.InexactFloat64()
	}
	return TransferRequestItemOutput{
		ID:                it.ID,
		OrgID:             it.OrgID,
		TransferRequestID: it.TransferRequestID,
		Seq:               it.Seq,
		ItemCode:          val.DerefStr(it.ItemCode),
		Name:              val.DerefStr(it.Name),
		SKU:               val.DerefStr(it.SKU),
		UOM:               it.UOM,
		PackageHU:         it.PackageHU,
		Quantity:          qty,
		FromLocation:      it.FromLocation,
		ToLocation:        it.ToLocation,
		InventoryID:       it.InventoryID,
		Data:              val.DerefStr(it.Data),
	}
}
