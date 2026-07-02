package domain

import (
	"time"

	"github.com/shopspring/decimal"

	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

// CreateOutboundOrderItemInput carries the caller-supplied fields for one
// line item of a new outbound order.
type CreateOutboundOrderItemInput struct {
	OutboundMethod   *string
	Code             *string
	Name             *string
	SKU              *string
	Barcode          *string
	UOM              *[]byte
	PackageHU        *[]byte
	ItemCount        *decimal.Decimal
	UnitValue        *decimal.Decimal
	TotalValue       *decimal.Decimal
	GrossWeight      *decimal.Decimal
	Volume           *decimal.Decimal
	ProductionDate   *time.Time
	ShelfLife        *int32
	ExpiryDate       *time.Time
	ProductDimension *[]byte
	ProductType      *[]byte
	Measure          *[]byte
}

// CreateOutboundOrderInput carries the caller-supplied fields for a new
// outbound order, its line items, and any attachments. There is no plain
// CreateOutboundOrder RPC in this wave — this input is consumed by a future
// OMS→WMS integration and by CreateFromBatchOrder (which additionally sets
// BatchOrderID/BatchOrder).
type CreateOutboundOrderInput struct {
	OrgID               string
	WarehouseCode       string
	General             []byte
	TotalCount          *[]byte
	TotalGrossWeight    *decimal.Decimal
	TotalValue          *decimal.Decimal
	TotalVolume         *decimal.Decimal
	Remark              *string
	Source              EOrderSource
	RefOMS              *[]byte
	AllowCreatePicklist *bool
	OutboundLocation    *[]byte
	Type                *string
	Priority            *string
	PriorityNumber      *decimal.Decimal
	Note                *string
	Transportation      *[]byte
	TotalCOD            *decimal.Decimal
	From                *[]byte
	To                  *[]byte
	ETA                 *time.Time
	ETD                 *time.Time
	Customer            *[]byte
	BatchOrder          *[]byte
	BatchOrderID        *string
	Items               []CreateOutboundOrderItemInput
	Attachments         []AttachmentItemInput
}

// AttachmentItemInput mirrors inbound_order's attachment input shape — kept
// local so this module doesn't cross-import another module's domain package.
type AttachmentItemInput struct {
	URL      string
	Name     string
	FileType *string
	Size     *int64
}

// ListOutboundOrdersInput narrows a paginated, filtered outbound-order list.
type ListOutboundOrdersInput struct {
	OrgID     string
	Search    *string
	WMSStatus *EOutboundStatus
	Source    *EOrderSource
	Limit     int32
	Offset    int32
}

// OutboundOrderItemOutput is the flattened, presentation-ready shape of one
// outbound order line item.
type OutboundOrderItemOutput struct {
	ID               string
	OrgID            string
	OutboundOrderID  string
	Seq              int32
	OutboundMethod   string
	Code             string
	Name             string
	SKU              string
	Barcode          string
	UOM              []byte
	PackageHU        []byte
	ItemCount        float64
	UnitValue        float64
	TotalValue       float64
	GrossWeight      float64
	Volume           float64
	ProductionDate   *time.Time
	ShelfLife        int32
	ExpiryDate       *time.Time
	ProductDimension []byte
	ProductType      []byte
	Measure          []byte
}

// OutboundOrderOutput is the flattened, presentation-ready shape of an
// outbound order header plus its line items — this proto has no separate
// "Detail" RPC, so GetOutboundOrder always returns items directly.
type OutboundOrderOutput struct {
	ID                  string
	OrgID               string
	WarehouseCode       string
	Code                string
	General             []byte
	TotalCount          []byte
	TotalGrossWeight    float64
	TotalValue          float64
	TotalVolume         float64
	Remark              string
	WMSStatus           string
	RefOMS              []byte
	Source              string
	AllowCreatePicklist bool
	OutboundLocation    []byte
	Type                string
	Priority            string
	PriorityNumber      float64
	Note                string
	Transportation      []byte
	TotalCOD            float64
	From                []byte
	To                  []byte
	ETA                 *time.Time
	ETD                 *time.Time
	Customer            []byte
	PicklistID          string
	PicklistNo          string
	BatchOrder          []byte
	BatchOrderID        string
	CreatedAt           time.Time
	UpdatedAt           time.Time
	Version             int32
	Items               []OutboundOrderItemOutput
}

// ToOutput builds the flattened header+items output from domain aggregates
// (used by the command path, which already holds domain types in memory).
func ToOutput(o *OutboundOrder) *OutboundOrderOutput {
	if o == nil {
		return nil
	}
	items := make([]OutboundOrderItemOutput, len(o.Items))
	for i, it := range o.Items {
		items[i] = itemToOutput(it)
	}
	return &OutboundOrderOutput{
		ID:                  o.ID,
		OrgID:               o.OrgID,
		WarehouseCode:       o.WarehouseCode,
		Code:                o.Code,
		General:             o.General,
		TotalCount:          derefBytes(o.TotalCount),
		TotalGrossWeight:    decInexact(o.TotalGrossWeight),
		TotalValue:          decInexact(o.TotalValue),
		TotalVolume:         decInexact(o.TotalVolume),
		Remark:              val.DerefStr(o.Remark),
		WMSStatus:           string(o.WMSStatus),
		RefOMS:              derefBytes(o.RefOMS),
		Source:              string(o.Source),
		AllowCreatePicklist: val.DerefBool(o.AllowCreatePicklist),
		OutboundLocation:    derefBytes(o.OutboundLocation),
		Type:                val.DerefStr(o.Type),
		Priority:            val.DerefStr(o.Priority),
		PriorityNumber:      decInexact(o.PriorityNumber),
		Note:                val.DerefStr(o.Note),
		Transportation:      derefBytes(o.Transportation),
		TotalCOD:            decInexact(o.TotalCOD),
		From:                derefBytes(o.From),
		To:                  derefBytes(o.To),
		ETA:                 o.ETA,
		ETD:                 o.ETD,
		Customer:            derefBytes(o.Customer),
		PicklistID:          val.DerefStr(o.PicklistID),
		PicklistNo:          val.DerefStr(o.PicklistNo),
		BatchOrder:          derefBytes(o.BatchOrder),
		BatchOrderID:        val.DerefStr(o.BatchOrderID),
		CreatedAt:           o.CreatedAt,
		UpdatedAt:           o.UpdatedAt,
		Version:             o.Version,
		Items:               items,
	}
}

func itemToOutput(it OutboundOrderItem) OutboundOrderItemOutput {
	var shelfLife int32
	if it.ShelfLife != nil {
		shelfLife = *it.ShelfLife
	}
	return OutboundOrderItemOutput{
		ID:               it.ID,
		OrgID:            it.OrgID,
		OutboundOrderID:  it.OutboundOrderID,
		Seq:              it.Seq,
		OutboundMethod:   val.DerefStr(it.OutboundMethod),
		Code:             val.DerefStr(it.Code),
		Name:             val.DerefStr(it.Name),
		SKU:              val.DerefStr(it.SKU),
		Barcode:          val.DerefStr(it.Barcode),
		UOM:              derefBytes(it.UOM),
		PackageHU:        derefBytes(it.PackageHU),
		ItemCount:        decInexact(it.ItemCount),
		UnitValue:        decInexact(it.UnitValue),
		TotalValue:       decInexact(it.TotalValue),
		GrossWeight:      decInexact(it.GrossWeight),
		Volume:           decInexact(it.Volume),
		ProductionDate:   it.ProductionDate,
		ShelfLife:        shelfLife,
		ExpiryDate:       it.ExpiryDate,
		ProductDimension: derefBytes(it.ProductDimension),
		ProductType:      derefBytes(it.ProductType),
		Measure:          derefBytes(it.Measure),
	}
}

func decInexact(d *decimal.Decimal) float64 {
	if d == nil {
		return 0
	}
	return d.InexactFloat64()
}

func derefBytes(b *[]byte) []byte {
	if b == nil {
		return nil
	}
	return *b
}
