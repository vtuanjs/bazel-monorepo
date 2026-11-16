package transport

import (
	"context"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inbound_order/domain"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inbound_order/usecase"
	"github.com/vtuanjsorg/monorepo/libs/go/api"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	wmsv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/wms/v1"
)

// Handler serves InboundOrderService. There is no CreateInboundOrder RPC in
// this wave — inbound orders are created by the OMS→WMS Kafka consumer (a
// later wave); see usecase.Command.CreateInboundOrder.
type Handler struct {
	cmd *usecase.Command
	qry *usecase.Query
}

func NewHandler(cmd *usecase.Command, qry *usecase.Query) *Handler {
	return &Handler{cmd: cmd, qry: qry}
}

func (h *Handler) ListInboundOrders(
	ctx context.Context,
	req *connect.Request[wmsv1.ListInboundOrdersRequest],
) (*connect.Response[wmsv1.ListInboundOrdersResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	in := filterFromProto(req.Msg.Filter, orgID)

	list, total, err := h.qry.ListInboundOrders(ctx, in)
	if err != nil {
		return nil, api.NewRPCError(err)
	}

	msgs := make([]*wmsv1.InboundOrder, len(list))
	for i := range list {
		msgs[i] = toProto(&list[i])
	}
	return api.ResOK(&wmsv1.ListInboundOrdersResponse{
		InboundOrders: msgs,
		Total:         total,
	})
}

func (h *Handler) ExportInboundOrders(
	_ context.Context,
	_ *connect.Request[wmsv1.ExportInboundOrdersRequest],
) (*connect.Response[wmsv1.ExportInboundOrdersResponse], error) {
	return api.ResOK(&wmsv1.ExportInboundOrdersResponse{})
}

func (h *Handler) CountInboundOrders(
	ctx context.Context,
	req *connect.Request[wmsv1.CountInboundOrdersRequest],
) (*connect.Response[wmsv1.CountInboundOrdersResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	in := filterFromProto(req.Msg.Filter, orgID)

	total, err := h.qry.CountInboundOrders(ctx, in)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.CountInboundOrdersResponse{Total: total})
}

// FilteringOptions returns the static wms_status/source enum value lists —
// no distinct-values-in-use query, an acceptable simplification for this
// task's scope.
func (h *Handler) FilteringOptions(
	ctx context.Context,
	_ *connect.Request[wmsv1.FilteringOptionsRequest],
) (*connect.Response[wmsv1.FilteringOptionsResponse], error) {
	wmsStatuses, sources := h.qry.FilteringOptions(ctx)
	return api.ResOK(&wmsv1.FilteringOptionsResponse{
		WmsStatuses: wmsStatuses,
		Sources:     sources,
	})
}

func (h *Handler) GetInboundOrder(
	ctx context.Context,
	req *connect.Request[wmsv1.GetInboundOrderRequest],
) (*connect.Response[wmsv1.GetInboundOrderResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.qry.GetInboundOrder(ctx, req.Msg.Id, orgID)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.GetInboundOrderResponse{InboundOrder: toProto(out)})
}

func (h *Handler) GetInboundOrderDetail(
	ctx context.Context,
	req *connect.Request[wmsv1.GetInboundOrderDetailRequest],
) (*connect.Response[wmsv1.GetInboundOrderDetailResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.qry.GetInboundOrderDetail(ctx, req.Msg.Id, orgID)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.GetInboundOrderDetailResponse{InboundOrder: toDetailProto(out)})
}

// GetActivities is stubbed to return an empty list: wms-service's audit
// trail (middlewares.NewAuditLogger) is a write-only, fire-and-forget Kafka
// publisher with no queryable per-entity read API. Wiring a real activity
// feed is out of scope for this task — see proto/wms/v1/inbound_order.proto.
func (h *Handler) GetActivities(
	_ context.Context,
	_ *connect.Request[wmsv1.GetActivitiesRequest],
) (*connect.Response[wmsv1.GetActivitiesResponse], error) {
	return api.ResOK(&wmsv1.GetActivitiesResponse{Activities: []*wmsv1.ActivityEntry{}})
}

// GetTracking is stubbed to return an empty list — see GetActivities.
func (h *Handler) GetTracking(
	_ context.Context,
	_ *connect.Request[wmsv1.GetTrackingRequest],
) (*connect.Response[wmsv1.GetTrackingResponse], error) {
	return api.ResOK(&wmsv1.GetTrackingResponse{Tracking: []*wmsv1.TrackingEntry{}})
}

func (h *Handler) AcceptInboundOrder(
	ctx context.Context,
	req *connect.Request[wmsv1.AcceptInboundOrderRequest],
) (*connect.Response[wmsv1.AcceptInboundOrderResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.cmd.AcceptInboundOrder(ctx, req.Msg.Id, orgID, req.Msg.Version)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.AcceptInboundOrderResponse{Order: toProto(out)})
}

func (h *Handler) CancelInboundOrder(
	ctx context.Context,
	req *connect.Request[wmsv1.CancelInboundOrderRequest],
) (*connect.Response[wmsv1.CancelInboundOrderResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.cmd.CancelInboundOrder(ctx, req.Msg.Id, orgID, req.Msg.Version)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.CancelInboundOrderResponse{Order: toProto(out)})
}

func (h *Handler) CompleteInboundOrder(
	ctx context.Context,
	req *connect.Request[wmsv1.CompleteInboundOrderRequest],
) (*connect.Response[wmsv1.CompleteInboundOrderResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.cmd.CompleteInboundOrder(ctx, req.Msg.Id, orgID, req.Msg.Version, qcFromProto(req.Msg.QualityControl))
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.CompleteInboundOrderResponse{Order: toProto(out)})
}

func optStr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func filterFromProto(f *wmsv1.ListInboundOrdersFilter, orgID string) domain.ListInboundOrdersInput {
	var page, limit int32 = 1, 20
	var search *string
	var wmsStatus *domain.EInboundStatus
	var source *domain.EOrderSource
	if f != nil {
		if f.Input != nil {
			if f.Input.Page > 0 {
				page = f.Input.Page
			}
			if f.Input.Limit > 0 {
				limit = f.Input.Limit
			}
			search = optStr(f.Input.Search)
		}
		if f.WmsStatus != "" {
			v := domain.EInboundStatus(f.WmsStatus)
			wmsStatus = &v
		}
		if f.Source != "" {
			v := domain.EOrderSource(f.Source)
			source = &v
		}
	}
	offset := (page - 1) * limit
	return domain.ListInboundOrdersInput{
		OrgID:     orgID,
		Search:    search,
		WMSStatus: wmsStatus,
		Source:    source,
		Limit:     limit,
		Offset:    offset,
	}
}

func qcFromProto(qc wmsv1.QualityControl) domain.EQualityControl {
	switch qc {
	case wmsv1.QualityControl_QUALITY_CONTROL_FULL_RECEIVED:
		return domain.QCFullReceived
	case wmsv1.QualityControl_QUALITY_CONTROL_FULL_RECEIVED_DAMAGED:
		return domain.QCFullReceivedDamaged
	case wmsv1.QualityControl_QUALITY_CONTROL_INSUFFICIENT:
		return domain.QCInsufficient
	case wmsv1.QualityControl_QUALITY_CONTROL_INSUFFICIENT_DAMAGED:
		return domain.QCInsufficientDamaged
	case wmsv1.QualityControl_QUALITY_CONTROL_RETURN_ALL:
		return domain.QCReturnAll
	case wmsv1.QualityControl_QUALITY_CONTROL_RETURN_DAMAGED:
		return domain.QCReturnDamaged
	default:
		return ""
	}
}

func toProto(o *domain.InboundOrderOutput) *wmsv1.InboundOrder {
	if o == nil {
		return nil
	}
	return &wmsv1.InboundOrder{
		Id:                     o.ID,
		OrgId:                  o.OrgID,
		Code:                   o.Code,
		WarehouseCode:          o.WarehouseCode,
		Warehouse:              o.Warehouse,
		Transporter:            o.Transporter,
		Transportation:         o.Transportation,
		General:                o.General,
		TotalCount:             o.TotalCount,
		TotalGrossWeight:       o.TotalGrossWeight,
		TotalVolume:            o.TotalVolume,
		TotalValue:             o.TotalValue,
		Remark:                 o.Remark,
		WmsStatus:              o.WMSStatus,
		QcStatus:               o.QCStatus,
		Source:                 o.Source,
		RefOms:                 o.RefOMS,
		AllowCreateReceiptNote: o.AllowCreateReceiptNote,
		CreatedAt:              timestamppb.New(o.CreatedAt),
		UpdatedAt:              timestamppb.New(o.UpdatedAt),
		Version:                o.Version,
	}
}

func toDetailProto(d *domain.InboundOrderDetailOutput) *wmsv1.InboundOrderDetail {
	if d == nil {
		return nil
	}
	items := make([]*wmsv1.InboundOrderItem, len(d.Items))
	for i := range d.Items {
		items[i] = toItemProto(&d.Items[i])
	}
	return &wmsv1.InboundOrderDetail{
		Header: toProto(&d.Header),
		Items:  items,
	}
}

func toItemProto(it *domain.InboundOrderItemOutput) *wmsv1.InboundOrderItem {
	msg := &wmsv1.InboundOrderItem{
		Id:               it.ID,
		OrgId:            it.OrgID,
		InboundOrderId:   it.InboundOrderID,
		Seq:              it.Seq,
		BatchNo:          it.BatchNo,
		Code:             it.Code,
		Name:             it.Name,
		Sku:              it.SKU,
		Barcode:          it.Barcode,
		Uom:              it.UOM,
		PackageHu:        it.PackageHU,
		ItemCount:        it.ItemCount,
		UnitValue:        it.UnitValue,
		TotalValue:       it.TotalValue,
		GrossWeight:      it.GrossWeight,
		Volume:           it.Volume,
		ShelfLife:        it.ShelfLife,
		ProductDimension: it.ProductDimension,
		ProductType:      it.ProductType,
		Measure:          it.Measure,
	}
	if it.ProductionDate != nil {
		msg.ProductionDate = timestamppb.New(*it.ProductionDate)
	}
	if it.ExpiryDate != nil {
		msg.ExpiryDate = timestamppb.New(*it.ExpiryDate)
	}
	return msg
}
