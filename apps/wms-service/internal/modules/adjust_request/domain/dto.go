package domain

import (
	"time"

	"github.com/shopspring/decimal"

	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

// CreateAdjustRequestItemInput carries the caller-supplied fields for one line
// item of a stock adjustment request.
type CreateAdjustRequestItemInput struct {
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
}

// CreateAdjustRequestInput carries the caller-supplied fields for a new
// adjustment request and its line items.
type CreateAdjustRequestInput struct {
	OrgID  string
	Remark *string
	Items  []CreateAdjustRequestItemInput
}

// ListAdjustRequestsInput narrows a paginated adjust-request list.
type ListAdjustRequestsInput struct {
	OrgID  string
	Limit  int32
	Offset int32
}

// AdjustRequestItemOutput is the flattened, presentation-ready shape of one
// adjustment line item.
type AdjustRequestItemOutput struct {
	ID               string
	OrgID            string
	AdjustRequestID  string
	Seq              int32
	Code             string
	Name             string
	SKU              string
	PackageHU        []byte
	Location         []byte
	SystemQuantity   float64
	CBM              float64
	AdjustType       string
	AdjustQuantity   float64
	FinalQuantity    float64
	Reason           string
	Remark           string
	AdjustExpiryDate *time.Time
	InventoryID      string
}

// AdjustRequestOutput is the flattened, presentation-ready shape of an
// adjustment request header plus its line items.
type AdjustRequestOutput struct {
	ID        string
	OrgID     string
	Code      string
	Remark    string
	Items     []AdjustRequestItemOutput
	CreatedAt time.Time
	UpdatedAt time.Time
}

// ToOutput builds the flattened output from a domain aggregate (used by the
// command path, which already holds domain types in memory after Create).
func ToOutput(ar *AdjustRequest) *AdjustRequestOutput {
	if ar == nil {
		return nil
	}
	items := make([]AdjustRequestItemOutput, len(ar.Items))
	for i, it := range ar.Items {
		items[i] = itemToOutput(it)
	}
	return &AdjustRequestOutput{
		ID:        ar.ID,
		OrgID:     ar.OrgID,
		Code:      val.DerefStr(ar.Code),
		Remark:    val.DerefStr(ar.Remark),
		Items:     items,
		CreatedAt: ar.CreatedAt,
		UpdatedAt: ar.UpdatedAt,
	}
}

func itemToOutput(it AdjustRequestItem) AdjustRequestItemOutput {
	var systemQty, cbm, finalQty float64
	if it.SystemQuantity != nil {
		systemQty = it.SystemQuantity.InexactFloat64()
	}
	if it.CBM != nil {
		cbm = it.CBM.InexactFloat64()
	}
	if it.FinalQuantity != nil {
		finalQty = it.FinalQuantity.InexactFloat64()
	}
	return AdjustRequestItemOutput{
		ID:               it.ID,
		OrgID:            it.OrgID,
		AdjustRequestID:  it.AdjustRequestID,
		Seq:              it.Seq,
		Code:             it.Code,
		Name:             val.DerefStr(it.Name),
		SKU:              val.DerefStr(it.SKU),
		PackageHU:        it.PackageHU,
		Location:         it.Location,
		SystemQuantity:   systemQty,
		CBM:              cbm,
		AdjustType:       string(it.AdjustType),
		AdjustQuantity:   it.AdjustQuantity.InexactFloat64(),
		FinalQuantity:    finalQty,
		Reason:           string(it.Reason),
		Remark:           val.DerefStr(it.Remark),
		AdjustExpiryDate: it.AdjustExpiryDate,
		InventoryID:      it.InventoryID,
	}
}
