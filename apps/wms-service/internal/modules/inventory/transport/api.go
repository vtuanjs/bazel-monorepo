package transport

import (
	"context"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inventory/domain"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inventory/usecase"
	"github.com/vtuanjsorg/monorepo/libs/go/api"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	wmsv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/wms/v1"
)

// Handler implements wmsv1connect.InventoryServiceHandler. Every RPC is
// read/calc-only (stock is mutated via internal ledger commands, not the API).
type Handler struct {
	qry *usecase.Query
}

// NewHandler creates a new inventory transport handler.
func NewHandler(qry *usecase.Query) *Handler {
	return &Handler{qry: qry}
}

func tsProto(t *time.Time) *timestamppb.Timestamp {
	if t == nil {
		return nil
	}
	return timestamppb.New(*t)
}

func itemRefsFromProto(items []*wmsv1.ItemRef) []domain.ItemRefInput {
	out := make([]domain.ItemRefInput, len(items))
	for i, it := range items {
		out[i] = domain.ItemRefInput{No: it.No, PackageHUID: it.PackageHuId}
	}
	return out
}

func (h *Handler) WaitingImport(
	ctx context.Context,
	req *connect.Request[wmsv1.ItemsRequest],
) (*connect.Response[wmsv1.InventoryWaitingImportResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.qry.WaitingImport(ctx, orgID, itemRefsFromProto(req.Msg.Items))
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	msgs := make([]*wmsv1.InventoryWaitingImport, len(out))
	for i, w := range out {
		msgs[i] = &wmsv1.InventoryWaitingImport{No: w.No, PackageHuId: w.PackageHUID, Quantity: w.Quantity}
	}
	return api.ResOK(&wmsv1.InventoryWaitingImportResponse{Items: msgs})
}

func (h *Handler) WaitingExport(
	ctx context.Context,
	req *connect.Request[wmsv1.ItemsRequest],
) (*connect.Response[wmsv1.InventoryWaitingExportResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.qry.WaitingExport(ctx, orgID, itemRefsFromProto(req.Msg.Items))
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	msgs := make([]*wmsv1.InventoryWaitingExport, len(out))
	for i, w := range out {
		msgs[i] = &wmsv1.InventoryWaitingExport{No: w.No, PackageHuId: w.PackageHUID, Quantity: w.Quantity}
	}
	return api.ResOK(&wmsv1.InventoryWaitingExportResponse{Items: msgs})
}

func (h *Handler) AtPoint(
	ctx context.Context,
	req *connect.Request[wmsv1.ItemsRequest],
) (*connect.Response[wmsv1.InventoryAtPointResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.qry.AtPoint(ctx, orgID, itemRefsFromProto(req.Msg.Items))
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	msgs := make([]*wmsv1.InventoryAtPoint, len(out))
	for i, ap := range out {
		locs := make([]*wmsv1.InventoryLocationBreakdown, len(ap.Locations))
		for j, l := range ap.Locations {
			locs[j] = &wmsv1.InventoryLocationBreakdown{
				LocationId:   l.LocationID,
				LocationCode: l.LocationCode,
				InventoryId:  l.InventoryID,
				Quantity:     l.Quantity,
				BatchNo:      l.BatchNo,
				LotNo:        l.LotNo,
				ExpiryDate:   tsProto(l.ExpiryDate),
				ReceivedDate: tsProto(l.ReceivedDate),
			}
		}
		msgs[i] = &wmsv1.InventoryAtPoint{No: ap.No, PackageHuId: ap.PackageHUID, Quantity: ap.Quantity, Locations: locs}
	}
	return api.ResOK(&wmsv1.InventoryAtPointResponse{Items: msgs})
}

func (h *Handler) Total(
	ctx context.Context,
	req *connect.Request[wmsv1.ItemsRequest],
) (*connect.Response[wmsv1.InventoryTotalResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.qry.Total(ctx, orgID, itemRefsFromProto(req.Msg.Items))
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	msgs := make([]*wmsv1.InventoryTotal, len(out))
	for i, t := range out {
		msgs[i] = &wmsv1.InventoryTotal{No: t.No, PackageHuId: t.PackageHUID, Quantity: t.Quantity, WaitingImport: t.WaitingImport}
	}
	return api.ResOK(&wmsv1.InventoryTotalResponse{Items: msgs})
}

func stockMsg(s domain.InventoryStockOutput) *wmsv1.InventoryStock {
	return &wmsv1.InventoryStock{
		InventoryId:   s.InventoryID,
		ItemCode:      s.ItemCode,
		ItemName:      s.ItemName,
		ItemPackageHu: s.ItemPackageHU,
		Quantity:      s.Quantity,
		LocationId:    s.LocationID,
		LocationCode:  s.LocationCode,
		BatchNo:       s.BatchNo,
		LotNo:         s.LotNo,
		ExpiryDate:    tsProto(s.ExpiryDate),
		ReceivedDate:  tsProto(s.ReceivedDate),
	}
}

func stockListInput(orgID string, input *wmsv1.ListInput, filter *wmsv1.TransferAdjustFilter) domain.ListStockInput {
	in := domain.ListStockInput{OrgID: orgID}
	if input != nil {
		in.Page = input.Page
		in.Limit = input.Limit
	}
	if filter != nil {
		if filter.ItemCode != "" {
			in.ItemCode = &filter.ItemCode
		}
		if filter.LocationCode != "" {
			in.LocationCode = &filter.LocationCode
		}
		if filter.CustomerId != "" {
			in.CustomerID = &filter.CustomerId
		}
	}
	return in
}

func (h *Handler) TransferRequestStock(
	ctx context.Context,
	req *connect.Request[wmsv1.ListInventoryTransferRequest],
) (*connect.Response[wmsv1.InventoryTransferResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, total, err := h.qry.TransferRequestStock(ctx, stockListInput(orgID, req.Msg.Input, req.Msg.Filter))
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	msgs := make([]*wmsv1.InventoryStock, len(out))
	for i, s := range out {
		msgs[i] = stockMsg(s)
	}
	return api.ResOK(&wmsv1.InventoryTransferResponse{Items: msgs, Total: total})
}

func (h *Handler) AdjustRequestStock(
	ctx context.Context,
	req *connect.Request[wmsv1.ListInventoryAdjustRequest],
) (*connect.Response[wmsv1.InventoryAdjustResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, total, err := h.qry.AdjustRequestStock(ctx, stockListInput(orgID, req.Msg.Input, req.Msg.Filter))
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	msgs := make([]*wmsv1.InventoryStock, len(out))
	for i, s := range out {
		msgs[i] = stockMsg(s)
	}
	return api.ResOK(&wmsv1.InventoryAdjustResponse{Items: msgs, Total: total})
}

func (h *Handler) RecommendPickup(
	ctx context.Context,
	req *connect.Request[wmsv1.RecommendPickupRequest],
) (*connect.Response[wmsv1.RecommendPickupResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	in := domain.RecommendPickupInput{
		OrgID:       orgID,
		ItemCode:    req.Msg.No,
		PackageHUID: req.Msg.PackageHuId,
		Quantity:    req.Msg.Quantity,
	}
	if req.Msg.LocationCode != "" {
		in.LocationCode = &req.Msg.LocationCode
	}
	out, err := h.qry.RecommendPickup(ctx, in)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	msgs := make([]*wmsv1.RecommendPickupItem, len(out))
	for i, r := range out {
		msgs[i] = &wmsv1.RecommendPickupItem{
			InventoryId:  r.InventoryID,
			LocationId:   r.LocationID,
			LocationCode: r.LocationCode,
			ZoneId:       r.ZoneID,
			ZoneCode:     r.ZoneCode,
			Quantity:     r.Quantity,
			BatchNo:      r.BatchNo,
			LotNo:        r.LotNo,
			ExpiryDate:   tsProto(r.ExpiryDate),
		}
	}
	return api.ResOK(&wmsv1.RecommendPickupResponse{Items: msgs})
}

func zoneLocMsgs(out []domain.RecommendZoneLocationOutput) []*wmsv1.RecommendZoneLocation {
	msgs := make([]*wmsv1.RecommendZoneLocation, len(out))
	for i, r := range out {
		msgs[i] = &wmsv1.RecommendZoneLocation{
			LocationId:   r.LocationID,
			LocationCode: r.LocationCode,
			Available:    r.Available,
		}
	}
	return msgs
}

func (h *Handler) RecommendPutawayByZone(
	ctx context.Context,
	req *connect.Request[wmsv1.RecommendPutawayByZoneRequest],
) (*connect.Response[wmsv1.PutAwayRecommendByZoneResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.qry.RecommendPutawayByZone(ctx, domain.RecommendByZoneInput{
		OrgID:       orgID,
		ZoneID:      req.Msg.ZoneId,
		ItemCode:    req.Msg.No,
		PackageHUID: req.Msg.PackageHuId,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.PutAwayRecommendByZoneResponse{Locations: zoneLocMsgs(out)})
}

func (h *Handler) RecommendPicklistByZone(
	ctx context.Context,
	req *connect.Request[wmsv1.RecommendPicklistByZoneRequest],
) (*connect.Response[wmsv1.PicklistRecommendByZoneResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.qry.RecommendPicklistByZone(ctx, domain.RecommendByZoneInput{
		OrgID:       orgID,
		ZoneID:      req.Msg.ZoneId,
		ItemCode:    req.Msg.No,
		PackageHUID: req.Msg.PackageHuId,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.PicklistRecommendByZoneResponse{Locations: zoneLocMsgs(out)})
}
