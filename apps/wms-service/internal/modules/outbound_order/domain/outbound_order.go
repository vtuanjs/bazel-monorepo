package domain

import (
	"time"

	"github.com/shopspring/decimal"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
)

// EOutboundStatus is the lifecycle status of an outbound (shipping) order. It
// mirrors the DB `wms_status_outbound` enum.
type EOutboundStatus string

const (
	OutboundStatusDraft     EOutboundStatus = "DRAFT"
	OutboundStatusNew       EOutboundStatus = "NEW"
	OutboundStatusAccepted  EOutboundStatus = "ACCEPTED"
	OutboundStatusPicking   EOutboundStatus = "PICKING"
	OutboundStatusPicked    EOutboundStatus = "PICKED"
	OutboundStatusPacking   EOutboundStatus = "PACKING"
	OutboundStatusPacked    EOutboundStatus = "PACKED"
	OutboundStatusCompleted EOutboundStatus = "COMPLETED"
	OutboundStatusCancelled EOutboundStatus = "CANCELLED"
	OutboundStatusHandover  EOutboundStatus = "HANDOVER"
)

// AllowAccept reports whether an order in this status may transition to
// ACCEPTED. Only NEW → ACCEPTED is allowed.
func (s EOutboundStatus) AllowAccept() bool {
	return s == OutboundStatusNew
}

// AllowCancel reports whether an order in this status may transition to
// CANCELLED. Allowed from NEW or ACCEPTED; rejected from PICKING/PICKED/
// PACKING/PACKED/COMPLETED/CANCELLED/HANDOVER (and any other status).
// Picking/Packing/Completed transitions belong to the picklist/packing
// modules — not built here.
func (s EOutboundStatus) AllowCancel() bool {
	switch s {
	case OutboundStatusNew, OutboundStatusAccepted:
		return true
	default:
		return false
	}
}

// EThirdPartyLogistic mirrors the DB `third_party_logistic` enum — the set
// of supported shipping carriers. No column on outbound_orders references
// this enum yet (transportation carrier is carried denormalized inside the
// `transportation` JSONB blob), so sqlc never generates a Go type for it;
// these constants exist purely to back the ShippingCarriers RPC.
type EThirdPartyLogistic string

const (
	CarrierGHN      EThirdPartyLogistic = "GHN"
	CarrierLalamove EThirdPartyLogistic = "LALAMOVE"
	CarrierGHTK     EThirdPartyLogistic = "GHTK"
	CarrierNinjaVan EThirdPartyLogistic = "NINJA_VAN"
	CarrierAhamove  EThirdPartyLogistic = "AHAMOVE"
)

// AllThirdPartyLogisticValues returns every EThirdPartyLogistic value, in
// the same order as the DB enum definition.
func AllThirdPartyLogisticValues() []EThirdPartyLogistic {
	return []EThirdPartyLogistic{
		CarrierGHN,
		CarrierLalamove,
		CarrierGHTK,
		CarrierNinjaVan,
		CarrierAhamove,
	}
}

// EOrderSource identifies which system originated an outbound order. It
// mirrors the DB `order_source` enum (shared with inbound_order — created by
// migration 015).
type EOrderSource string

const (
	SourceWMS EOrderSource = "WMS"
	SourceOMS EOrderSource = "OMS"
)

// OutboundOrder is the header of a warehouse outbound (shipping) order.
type OutboundOrder struct {
	ID                  string
	OrgID               string
	CreatedAt           time.Time
	UpdatedAt           time.Time
	CreatedByID         *string
	UpdatedByID         *string
	DeletedAt           *time.Time
	Version             int32
	WarehouseCode       string
	Code                string
	General             []byte
	TotalCount          *[]byte
	TotalGrossWeight    *decimal.Decimal
	TotalValue          *decimal.Decimal
	TotalVolume         *decimal.Decimal
	Remark              *string
	WMSStatus           EOutboundStatus
	RefOMS              *[]byte
	Source              EOrderSource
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
	PicklistID          *string
	PicklistNo          *string
	BatchOrder          *[]byte
	BatchOrderID        *string
	Items               []OutboundOrderItem
}

// OutboundOrderItem is one line item of an outbound (shipping) order.
type OutboundOrderItem struct {
	ID               string
	OrgID            string
	OutboundOrderID  string
	Seq              int32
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

// checkVersion rejects a transition attempted against a stale snapshot of the
// order: the caller's expected version must match the loaded row.
func (o *OutboundOrder) checkVersion(expected int32) error {
	if o.Version != expected {
		return errs.NewConflictError("OUTBOUND_ORDER_UPDATE_CONFLICT", "outbound order was updated by another transaction, please retry", nil)
	}
	return nil
}

// Accept transitions the order NEW → ACCEPTED. Rejected when the expected
// version is stale or the order is in any other status.
func (o *OutboundOrder) Accept(expectedVersion int32) error {
	if err := o.checkVersion(expectedVersion); err != nil {
		return err
	}
	if !o.WMSStatus.AllowAccept() {
		return errs.NewValidationError("OUTBOUND_ORDER_INVALID_TRANSITION", "outbound order can only be accepted from NEW", nil)
	}
	o.WMSStatus = OutboundStatusAccepted
	return nil
}

// Cancel transitions the order NEW or ACCEPTED → CANCELLED. Rejected when the
// expected version is stale or the order is in any other status.
func (o *OutboundOrder) Cancel(expectedVersion int32) error {
	if err := o.checkVersion(expectedVersion); err != nil {
		return err
	}
	if !o.WMSStatus.AllowCancel() {
		return errs.NewValidationError("OUTBOUND_ORDER_INVALID_TRANSITION", "outbound order can only be cancelled from NEW or ACCEPTED", nil)
	}
	o.WMSStatus = OutboundStatusCancelled
	return nil
}

// NewOutboundOrder builds a fresh OutboundOrder header aggregate, starting in
// status NEW. Version is DB-managed (DEFAULT 1 on insert) and read back from
// the row.
func NewOutboundOrder(orgID, code string, in CreateOutboundOrderInput, actorID string) OutboundOrder {
	now := time.Now().UTC()
	source := in.Source
	if source == "" {
		source = SourceWMS
	}
	return OutboundOrder{
		ID:                  idutil.Uuidv7(),
		OrgID:               orgID,
		Code:                code,
		WarehouseCode:       in.WarehouseCode,
		General:             in.General,
		TotalCount:          in.TotalCount,
		TotalGrossWeight:    in.TotalGrossWeight,
		TotalValue:          in.TotalValue,
		TotalVolume:         in.TotalVolume,
		Remark:              in.Remark,
		WMSStatus:           OutboundStatusNew,
		RefOMS:              in.RefOMS,
		Source:              source,
		AllowCreatePicklist: in.AllowCreatePicklist,
		OutboundLocation:    in.OutboundLocation,
		Type:                in.Type,
		Priority:            in.Priority,
		PriorityNumber:      in.PriorityNumber,
		Note:                in.Note,
		Transportation:      in.Transportation,
		TotalCOD:            in.TotalCOD,
		From:                in.From,
		To:                  in.To,
		ETA:                 in.ETA,
		ETD:                 in.ETD,
		Customer:            in.Customer,
		BatchOrder:          in.BatchOrder,
		BatchOrderID:        in.BatchOrderID,
		CreatedAt:           now,
		UpdatedAt:           now,
		CreatedByID:         &actorID,
		UpdatedByID:         &actorID,
	}
}

// NewOutboundOrderItem builds a fresh OutboundOrderItem aggregate from caller
// input, stamping the parent id and 1-based sequence.
func NewOutboundOrderItem(orgID, outboundOrderID string, seq int32, in CreateOutboundOrderItemInput) OutboundOrderItem {
	return OutboundOrderItem{
		ID:               idutil.Uuidv7(),
		OrgID:            orgID,
		OutboundOrderID:  outboundOrderID,
		Seq:              seq,
		OutboundMethod:   in.OutboundMethod,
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
func (o *OutboundOrder) MarkUpdated(actorID string) {
	o.UpdatedAt = time.Now().UTC()
	o.UpdatedByID = &actorID
}
