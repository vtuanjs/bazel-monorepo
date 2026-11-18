package domain

import (
	"time"

	"github.com/shopspring/decimal"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
)

// EInboundStatus is the lifecycle status of an inbound (receiving) order. It
// mirrors the DB `wms_status_inbound` enum.
type EInboundStatus string

const (
	InboundStatusDraft      EInboundStatus = "DRAFT"
	InboundStatusNew        EInboundStatus = "NEW"
	InboundStatusReceiving  EInboundStatus = "RECEIVING"
	InboundStatusReceived   EInboundStatus = "RECEIVED"
	InboundStatusInProgress EInboundStatus = "IN_PROGRESS"
	InboundStatusCompleted  EInboundStatus = "COMPLETED"
	InboundStatusCancelled  EInboundStatus = "CANCELLED"
	InboundStatusAccepted   EInboundStatus = "ACCEPTED"
)

// AllowAccept reports whether an order in this status may transition to
// ACCEPTED. Only NEW → ACCEPTED is allowed.
func (s EInboundStatus) AllowAccept() bool {
	return s == InboundStatusNew
}

// AllowCancel reports whether an order in this status may transition to
// CANCELLED. Allowed from NEW or ACCEPTED; rejected from COMPLETED/CANCELLED
// (and any other status).
func (s EInboundStatus) AllowCancel() bool {
	switch s {
	case InboundStatusNew, InboundStatusAccepted:
		return true
	default:
		return false
	}
}

// AllowComplete reports whether an order in this status may transition to
// COMPLETED. Only ACCEPTED → COMPLETED is allowed.
func (s EInboundStatus) AllowComplete() bool {
	return s == InboundStatusAccepted
}

// EQualityControl is the receiving outcome recorded when an inbound order is
// completed. It mirrors the DB `quality_control` enum.
type EQualityControl string

const (
	QCFullReceived        EQualityControl = "FULL_RECEIVED"
	QCFullReceivedDamaged EQualityControl = "FULL_RECEIVED_DAMAGED"
	QCInsufficient        EQualityControl = "INSUFFICIENT"
	QCInsufficientDamaged EQualityControl = "INSUFFICIENT_DAMAGED"
	QCReturnAll           EQualityControl = "RETURN_ALL"
	QCReturnDamaged       EQualityControl = "RETURN_DAMAGED"
)

// EOrderSource identifies which system originated an inbound order. It
// mirrors the DB `order_source` enum.
type EOrderSource string

const (
	SourceWMS EOrderSource = "WMS"
	SourceOMS EOrderSource = "OMS"
)

// InboundOrder is the header of a warehouse inbound (receiving) order.
type InboundOrder struct {
	ID                     string
	OrgID                  string
	CreatedAt              time.Time
	UpdatedAt              time.Time
	CreatedByID            *string
	UpdatedByID            *string
	DeletedAt              *time.Time
	Version                int32
	Code                   string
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
	WMSStatus              EInboundStatus
	QCStatus               *EQualityControl
	Source                 EOrderSource
	RefOMS                 *[]byte
	AllowCreateReceiptNote *bool
	Items                  []InboundOrderItem
}

// InboundOrderItem is one line item of an inbound (receiving) order.
type InboundOrderItem struct {
	ID               string
	OrgID            string
	InboundOrderID   string
	Seq              int32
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

// checkVersion rejects a transition attempted against a stale snapshot of the
// order: the caller's expected version must match the loaded row.
func (o *InboundOrder) checkVersion(expected int32) error {
	if o.Version != expected {
		return errs.NewConflictError("INBOUND_ORDER_UPDATE_CONFLICT", "inbound order was updated by another transaction, please retry", nil)
	}
	return nil
}

// Accept transitions the order NEW → ACCEPTED. Rejected when the expected
// version is stale or the order is in any other status.
func (o *InboundOrder) Accept(expectedVersion int32) error {
	if err := o.checkVersion(expectedVersion); err != nil {
		return err
	}
	if !o.WMSStatus.AllowAccept() {
		return errs.NewValidationError("INBOUND_ORDER_INVALID_TRANSITION", "inbound order can only be accepted from NEW", nil)
	}
	o.WMSStatus = InboundStatusAccepted
	return nil
}

// Cancel transitions the order NEW or ACCEPTED → CANCELLED. Rejected when the
// expected version is stale or the order is in any other status.
func (o *InboundOrder) Cancel(expectedVersion int32) error {
	if err := o.checkVersion(expectedVersion); err != nil {
		return err
	}
	if !o.WMSStatus.AllowCancel() {
		return errs.NewValidationError("INBOUND_ORDER_INVALID_TRANSITION", "inbound order can only be cancelled from NEW or ACCEPTED", nil)
	}
	o.WMSStatus = InboundStatusCancelled
	return nil
}

// Complete transitions the order ACCEPTED → COMPLETED and records the
// quality-control outcome. Rejected when the expected version is stale or the
// order is in any other status.
func (o *InboundOrder) Complete(expectedVersion int32, qcStatus EQualityControl) error {
	if err := o.checkVersion(expectedVersion); err != nil {
		return err
	}
	if !o.WMSStatus.AllowComplete() {
		return errs.NewValidationError("INBOUND_ORDER_INVALID_TRANSITION", "inbound order can only be completed from ACCEPTED", nil)
	}
	o.WMSStatus = InboundStatusCompleted
	o.QCStatus = &qcStatus
	return nil
}

// NewInboundOrder builds a fresh InboundOrder header aggregate, starting in
// status NEW. Version is DB-managed (DEFAULT 1 on insert) and read back from
// the row.
func NewInboundOrder(orgID, code string, in CreateInboundOrderInput, actorID string) InboundOrder {
	now := time.Now().UTC()
	source := in.Source
	if source == "" {
		source = SourceWMS
	}
	return InboundOrder{
		ID:                     idutil.Uuidv7(),
		OrgID:                  orgID,
		Code:                   code,
		WarehouseCode:          in.WarehouseCode,
		Warehouse:              in.Warehouse,
		Transporter:            in.Transporter,
		Transportation:         in.Transportation,
		General:                in.General,
		TotalCount:             in.TotalCount,
		TotalGrossWeight:       in.TotalGrossWeight,
		TotalVolume:            in.TotalVolume,
		TotalValue:             in.TotalValue,
		Remark:                 in.Remark,
		WMSStatus:              InboundStatusNew,
		Source:                 source,
		RefOMS:                 in.RefOMS,
		AllowCreateReceiptNote: in.AllowCreateReceiptNote,
		CreatedAt:              now,
		UpdatedAt:              now,
		CreatedByID:            &actorID,
		UpdatedByID:            &actorID,
	}
}

// NewInboundOrderItem builds a fresh InboundOrderItem aggregate from caller
// input, stamping the parent id and 1-based sequence.
func NewInboundOrderItem(orgID, inboundOrderID string, seq int32, in CreateInboundOrderItemInput) InboundOrderItem {
	return InboundOrderItem{
		ID:               idutil.Uuidv7(),
		OrgID:            orgID,
		InboundOrderID:   inboundOrderID,
		Seq:              seq,
		BatchNo:          in.BatchNo,
		Code:             in.Code,
		Name:             in.Name,
		SKU:              in.SKU,
		Barcode:          in.Barcode,
		UOM:              in.UOM,
		PackageHU:        in.PackageHU,
		ItemCount:        in.ItemCount,
		UnitValue:        in.UnitValue,
		TotalValue:       in.TotalValue,
		GrossWeight:      in.GrossWeight,
		Volume:           in.Volume,
		ProductionDate:   in.ProductionDate,
		ShelfLife:        in.ShelfLife,
		ExpiryDate:       in.ExpiryDate,
		ProductDimension: in.ProductDimension,
		ProductType:      in.ProductType,
		Measure:          in.Measure,
	}
}

// MarkUpdated stamps the audit fields for a mutation made by actorID. Call it
// alongside every state-change method; version is bumped by the repository.
func (o *InboundOrder) MarkUpdated(actorID string) {
	o.UpdatedAt = time.Now().UTC()
	o.UpdatedByID = &actorID
}
