package domain

import (
	"time"

	"github.com/shopspring/decimal"

	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

// CreateInboundOrderItemInput carries the caller-supplied fields for one line
// item of a new inbound order.
type CreateInboundOrderItemInput struct {
	BatchNo          *string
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

// CreateInboundOrderInput carries the caller-supplied fields for a new
// inbound order, its line items, and any attachments. There is no
// CreateInboundOrder RPC in this wave — this input is consumed by the
// future OMS→WMS Kafka consumer (wms-6.1-consumer-oms).
type CreateInboundOrderInput struct {
	OrgID                  string
	WarehouseCode          string
	Warehouse              []byte
	Transporter            []byte
	Transportation         []byte
	General                []byte
	TotalCount             *[]byte
	TotalGrossWeight       *decimal.Decimal
	TotalVolume            *decimal.Decimal
	TotalValue             *decimal.Decimal
	Remark                 *string
	Source                 EOrderSource
	RefOMS                 *[]byte
	AllowCreateReceiptNote *bool
	Items                  []CreateInboundOrderItemInput
	Attachments            []AttachmentItemInput
}

// AttachmentItemInput mirrors partner's attachment input shape — kept local
// so this module doesn't cross-import another module's domain package.
type AttachmentItemInput struct {
	URL      string
	Name     string
	FileType *string
	Size     *int64
}

// ListInboundOrdersInput narrows a paginated, filtered inbound-order list.
type ListInboundOrdersInput struct {
	OrgID     string
	Search    *string
	WMSStatus *EInboundStatus
	Source    *EOrderSource
	Limit     int32
	Offset    int32
}

// InboundOrderItemOutput is the flattened, presentation-ready shape of one
// inbound order line item.
type InboundOrderItemOutput struct {
	ID               string
	OrgID            string
	InboundOrderID   string
	Seq              int32
	BatchNo          string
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

// InboundOrderOutput is the flattened, presentation-ready shape of an inbound
// order header (no items — see InboundOrderDetailOutput for the item list).
type InboundOrderOutput struct {
	ID                     string
	OrgID                  string
	Code                   string
	WarehouseCode          string
	Warehouse              []byte
	Transporter            []byte
	Transportation         []byte
	General                []byte
	TotalCount             []byte
	TotalGrossWeight       float64
	TotalVolume            float64
	TotalValue             float64
	Remark                 string
	WMSStatus              string
	QCStatus               string
	Source                 string
	RefOMS                 []byte
	AllowCreateReceiptNote bool
	CreatedAt              time.Time
	UpdatedAt              time.Time
	Version                int32
}

// InboundOrderDetailOutput is the header plus its line items.
type InboundOrderDetailOutput struct {
	Header InboundOrderOutput
	Items  []InboundOrderItemOutput
}

// ToOutput builds the flattened header output from a domain aggregate (used
// by the command path, which already holds domain types in memory).
func ToOutput(o *InboundOrder) *InboundOrderOutput {
	if o == nil {
		return nil
	}
	var qc string
	if o.QCStatus != nil {
		qc = string(*o.QCStatus)
	}
	return &InboundOrderOutput{
		ID:                     o.ID,
		OrgID:                  o.OrgID,
		Code:                   o.Code,
		WarehouseCode:          o.WarehouseCode,
		Warehouse:              o.Warehouse,
		Transporter:            o.Transporter,
		Transportation:         o.Transportation,
		General:                o.General,
		TotalCount:             derefBytes(o.TotalCount),
		TotalGrossWeight:       decInexact(o.TotalGrossWeight),
		TotalVolume:            decInexact(o.TotalVolume),
		TotalValue:             decInexact(o.TotalValue),
		Remark:                 val.DerefStr(o.Remark),
		WMSStatus:              string(o.WMSStatus),
		QCStatus:               qc,
		Source:                 string(o.Source),
		RefOMS:                 derefBytes(o.RefOMS),
		AllowCreateReceiptNote: val.DerefBool(o.AllowCreateReceiptNote),
		CreatedAt:              o.CreatedAt,
		UpdatedAt:              o.UpdatedAt,
		Version:                o.Version,
	}
}

// ToDetailOutput builds the flattened header+items output from domain
// aggregates.
func ToDetailOutput(o *InboundOrder, items []InboundOrderItem) *InboundOrderDetailOutput {
	if o == nil {
		return nil
	}
	out := make([]InboundOrderItemOutput, len(items))
	for i, it := range items {
		out[i] = itemToOutput(it)
	}
	return &InboundOrderDetailOutput{
		Header: *ToOutput(o),
		Items:  out,
	}
}

func itemToOutput(it InboundOrderItem) InboundOrderItemOutput {
	var shelfLife int32
	if it.ShelfLife != nil {
		shelfLife = *it.ShelfLife
	}
	return InboundOrderItemOutput{
		ID:               it.ID,
		OrgID:            it.OrgID,
		InboundOrderID:   it.InboundOrderID,
		Seq:              it.Seq,
		BatchNo:          val.DerefStr(it.BatchNo),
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
