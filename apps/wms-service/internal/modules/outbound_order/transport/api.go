package transport

import (
	"context"
	"time"

	"connectrpc.com/connect"
	"github.com/shopspring/decimal"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/domain"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/usecase"
	"github.com/vtuanjsorg/monorepo/libs/go/api"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	wmsv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/wms/v1"
)

// Handler serves OutboundOrderService. There is no plain CreateOutboundOrder
// RPC in this wave — outbound orders are created by a future OMS→WMS
// integration or via CreateFromBatchOrder; see
// usecase.Command.CreateOutboundOrder.
type Handler struct {
	cmd *usecase.Command
	qry *usecase.Query
}

func NewHandler(cmd *usecase.Command, qry *usecase.Query) *Handler {
	return &Handler{cmd: cmd, qry: qry}
}

func (h *Handler) ListOutboundOrders(
	ctx context.Context,
	req *connect.Request[wmsv1.ListOutboundOrdersRequest],
) (*connect.Response[wmsv1.ListOutboundOrdersResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	in := filterFromProto(req.Msg.Filter, orgID)

	list, total, err := h.qry.ListOutboundOrders(ctx, in)
	if err != nil {
		return nil, api.NewRPCError(err)
	}

	msgs := make([]*wmsv1.OutboundOrder, len(list))
	for i := range list {
		msgs[i] = toProto(&list[i])
	}
	return api.ResOK(&wmsv1.ListOutboundOrdersResponse{
		OutboundOrders: msgs,
		Total:          total,
	})
}

func (h *Handler) ExportOutboundOrders(
	_ context.Context,
	_ *connect.Request[wmsv1.ExportOutboundOrdersRequest],
) (*connect.Response[wmsv1.ExportOutboundOrdersResponse], error) {
	return api.ResOK(&wmsv1.ExportOutboundOrdersResponse{})
}

func (h *Handler) CountOutboundOrders(
	ctx context.Context,
	req *connect.Request[wmsv1.CountOutboundOrdersRequest],
) (*connect.Response[wmsv1.CountOutboundOrdersResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	in := filterFromProto(req.Msg.Filter, orgID)

	total, err := h.qry.CountOutboundOrders(ctx, in)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.CountOutboundOrdersResponse{Total: total})
}

// FilteringOptions returns the static wms_status/source enum value lists —
// no distinct-values-in-use query, an acceptable simplification for this
// task's scope.
func (h *Handler) FilteringOptions(
	ctx context.Context,
	_ *connect.Request[wmsv1.OutboundOrderServiceFilteringOptionsRequest],
) (*connect.Response[wmsv1.OutboundOrderServiceFilteringOptionsResponse], error) {
	wmsStatuses, sources := h.qry.FilteringOptions(ctx)
	return api.ResOK(&wmsv1.OutboundOrderServiceFilteringOptionsResponse{
		WmsStatuses: wmsStatuses,
		Sources:     sources,
	})
}

// AllOutboundOrders returns an unpaginated (capped) list using the same
// filters as ListOutboundOrders minus pagination.
func (h *Handler) AllOutboundOrders(
	ctx context.Context,
	req *connect.Request[wmsv1.AllOutboundOrdersRequest],
) (*connect.Response[wmsv1.AllOutboundOrdersResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	in := allFilterFromProto(req.Msg.Filter, orgID)

	list, err := h.qry.AllOutboundOrders(ctx, in)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	msgs := make([]*wmsv1.OutboundOrder, len(list))
	for i := range list {
		msgs[i] = toProto(&list[i])
	}
	return api.ResOK(&wmsv1.AllOutboundOrdersResponse{OutboundOrders: msgs})
}

// ShippingCarriers returns the static third_party_logistic enum value list.
func (h *Handler) ShippingCarriers(
	ctx context.Context,
	_ *connect.Request[wmsv1.ShippingCarriersRequest],
) (*connect.Response[wmsv1.ShippingCarriersResponse], error) {
	return api.ResOK(&wmsv1.ShippingCarriersResponse{Carriers: h.qry.ShippingCarriers(ctx)})
}

func (h *Handler) GetOutboundOrder(
	ctx context.Context,
	req *connect.Request[wmsv1.GetOutboundOrderRequest],
) (*connect.Response[wmsv1.GetOutboundOrderResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.qry.GetOutboundOrder(ctx, req.Msg.Id, orgID)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.GetOutboundOrderResponse{OutboundOrder: toProto(out)})
}

// GetActivities is stubbed to return an empty list: wms-service's audit
// trail (middlewares.NewAuditLogger) is a write-only, fire-and-forget Kafka
// publisher with no queryable per-entity read API. Wiring a real activity
// feed is out of scope for this task — see proto/wms/v1/outbound_order.proto.
func (h *Handler) GetActivities(
	_ context.Context,
	_ *connect.Request[wmsv1.OutboundOrderServiceGetActivitiesRequest],
) (*connect.Response[wmsv1.OutboundOrderServiceGetActivitiesResponse], error) {
	return api.ResOK(&wmsv1.OutboundOrderServiceGetActivitiesResponse{Activities: []*wmsv1.OutboundOrderActivityEntry{}})
}

// GetTracking is stubbed to return an empty list — see GetActivities.
func (h *Handler) GetTracking(
	_ context.Context,
	_ *connect.Request[wmsv1.OutboundOrderServiceGetTrackingRequest],
) (*connect.Response[wmsv1.OutboundOrderServiceGetTrackingResponse], error) {
	return api.ResOK(&wmsv1.OutboundOrderServiceGetTrackingResponse{Tracking: []*wmsv1.OutboundOrderTrackingEntry{}})
}

func (h *Handler) AcceptOutboundOrder(
	ctx context.Context,
	req *connect.Request[wmsv1.AcceptOutboundOrderRequest],
) (*connect.Response[wmsv1.AcceptOutboundOrderResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.cmd.AcceptOutboundOrder(ctx, req.Msg.Id, orgID, req.Msg.Version)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.AcceptOutboundOrderResponse{Order: toProto(out)})
}

func (h *Handler) CancelOutboundOrder(
	ctx context.Context,
	req *connect.Request[wmsv1.CancelOutboundOrderRequest],
) (*connect.Response[wmsv1.CancelOutboundOrderResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.cmd.CancelOutboundOrder(ctx, req.Msg.Id, orgID, req.Msg.Version)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.CancelOutboundOrderResponse{Order: toProto(out)})
}

// CreateFromBatchOrder creates an outbound order carrying a batch_order_id.
// batch_order (wms-4.2-batch-order) doesn't exist yet — batch_order_id is
// accepted as an opaque string with no validation against a real table.
func (h *Handler) CreateFromBatchOrder(
	ctx context.Context,
	req *connect.Request[wmsv1.CreateFromBatchOrderRequest],
) (*connect.Response[wmsv1.CreateFromBatchOrderResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	in := createInputFromBatchProto(req.Msg.Input, orgID)

	out, err := h.cmd.CreateFromBatchOrder(ctx, in)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.CreateFromBatchOrderResponse{Order: toProto(out)})
}

func optStr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func optBytes(b []byte) *[]byte {
	if len(b) == 0 {
		return nil
	}
	return &b
}

func optDecimal(v float64) *decimal.Decimal {
	if v == 0 {
		return nil
	}
	d := decimal.NewFromFloat(v)
	return &d
}

func optTime(ts *timestamppb.Timestamp) *time.Time {
	if ts == nil {
		return nil
	}
	t := ts.AsTime()
	return &t
}

func filterFromProto(f *wmsv1.ListOutboundOrdersFilter, orgID string) domain.ListOutboundOrdersInput {
	var page, limit int32 = 1, 20
	var search *string
	var wmsStatus *domain.EOutboundStatus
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
			v := domain.EOutboundStatus(f.WmsStatus)
			wmsStatus = &v
		}
		if f.Source != "" {
			v := domain.EOrderSource(f.Source)
			source = &v
		}
	}
	offset := (page - 1) * limit
	return domain.ListOutboundOrdersInput{
		OrgID:     orgID,
		Search:    search,
		WMSStatus: wmsStatus,
		Source:    source,
		Limit:     limit,
		Offset:    offset,
	}
}

func allFilterFromProto(f *wmsv1.AllOutboundOrdersFilter, orgID string) domain.ListOutboundOrdersInput {
	var search *string
	var wmsStatus *domain.EOutboundStatus
	var source *domain.EOrderSource
	if f != nil {
		search = optStr(f.Search)
		if f.WmsStatus != "" {
			v := domain.EOutboundStatus(f.WmsStatus)
			wmsStatus = &v
		}
		if f.Source != "" {
			v := domain.EOrderSource(f.Source)
			source = &v
		}
	}
	return domain.ListOutboundOrdersInput{
		OrgID:     orgID,
		Search:    search,
		WMSStatus: wmsStatus,
		Source:    source,
	}
}

func createInputFromBatchProto(in *wmsv1.CreateOrderFromBatchInput, orgID string) domain.CreateOutboundOrderInput {
	if in == nil {
		return domain.CreateOutboundOrderInput{OrgID: orgID}
	}
	items := make([]domain.CreateOutboundOrderItemInput, len(in.Items))
	for i, it := range in.Items {
		items[i] = domain.CreateOutboundOrderItemInput{
			OutboundMethod:   optStr(it.OutboundMethod),
			Code:             optStr(it.Code),
			Name:             optStr(it.Name),
			SKU:              optStr(it.Sku),
			Barcode:          optStr(it.Barcode),
			UOM:              optBytes(it.Uom),
			PackageHU:        optBytes(it.PackageHu),
			ItemCount:        optDecimal(it.ItemCount),
			UnitValue:        optDecimal(it.UnitValue),
			TotalValue:       optDecimal(it.TotalValue),
			GrossWeight:      optDecimal(it.GrossWeight),
			Volume:           optDecimal(it.Volume),
			ProductionDate:   optTime(it.ProductionDate),
			ShelfLife:        optInt32(it.ShelfLife),
			ExpiryDate:       optTime(it.ExpiryDate),
			ProductDimension: optBytes(it.ProductDimension),
			ProductType:      optBytes(it.ProductType),
			Measure:          optBytes(it.Measure),
		}
	}
	general := in.General
	if len(general) == 0 {
		general = []byte(`{}`)
	}
	return domain.CreateOutboundOrderInput{
		OrgID:            orgID,
		WarehouseCode:    in.WarehouseCode,
		General:          general,
		TotalCount:       optBytes(in.TotalCount),
		TotalGrossWeight: optDecimal(in.TotalGrossWeight),
		TotalValue:       optDecimal(in.TotalValue),
		TotalVolume:      optDecimal(in.TotalVolume),
		Remark:           optStr(in.Remark),
		OutboundLocation: optBytes(in.OutboundLocation),
		Type:             optStr(in.Type),
		Priority:         optStr(in.Priority),
		PriorityNumber:   optDecimal(in.PriorityNumber),
		Note:             optStr(in.Note),
		Transportation:   optBytes(in.Transportation),
		TotalCOD:         optDecimal(in.TotalCod),
		From:             optBytes(in.From),
		To:               optBytes(in.To),
		ETA:              optTime(in.Eta),
		ETD:              optTime(in.Etd),
		Customer:         optBytes(in.Customer),
		BatchOrder:       optBytes(in.BatchOrder),
		BatchOrderID:     optStr(in.BatchOrderId),
		Items:            items,
	}
}

func optInt32(v int32) *int32 {
	if v == 0 {
		return nil
	}
	return &v
}

func toProto(o *domain.OutboundOrderOutput) *wmsv1.OutboundOrder {
	if o == nil {
		return nil
	}
	items := make([]*wmsv1.OutboundOrderItem, len(o.Items))
	for i := range o.Items {
		items[i] = toItemProto(&o.Items[i])
	}
	msg := &wmsv1.OutboundOrder{
		Id:                  o.ID,
		OrgId:               o.OrgID,
		WarehouseCode:       o.WarehouseCode,
		Code:                o.Code,
		General:             o.General,
		TotalCount:          o.TotalCount,
		TotalGrossWeight:    o.TotalGrossWeight,
		TotalValue:          o.TotalValue,
		TotalVolume:         o.TotalVolume,
		Remark:              o.Remark,
		WmsStatus:           o.WMSStatus,
		RefOms:              o.RefOMS,
		Source:              o.Source,
		AllowCreatePicklist: o.AllowCreatePicklist,
		OutboundLocation:    o.OutboundLocation,
		Type:                o.Type,
		Priority:            o.Priority,
		PriorityNumber:      o.PriorityNumber,
		Note:                o.Note,
		Transportation:      o.Transportation,
		TotalCod:            o.TotalCOD,
		From:                o.From,
		To:                  o.To,
		Customer:            o.Customer,
		PicklistId:          o.PicklistID,
		PicklistNo:          o.PicklistNo,
		BatchOrder:          o.BatchOrder,
		BatchOrderId:        o.BatchOrderID,
		CreatedAt:           timestamppb.New(o.CreatedAt),
		UpdatedAt:           timestamppb.New(o.UpdatedAt),
		Version:             o.Version,
		Items:               items,
	}
	if o.ETA != nil {
		msg.Eta = timestamppb.New(*o.ETA)
	}
	if o.ETD != nil {
		msg.Etd = timestamppb.New(*o.ETD)
	}
	return msg
}

func toItemProto(it *domain.OutboundOrderItemOutput) *wmsv1.OutboundOrderItem {
	msg := &wmsv1.OutboundOrderItem{
		Id:               it.ID,
		OrgId:            it.OrgID,
		OutboundOrderId:  it.OutboundOrderID,
		Seq:              it.Seq,
		OutboundMethod:   it.OutboundMethod,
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
