package transport

import (
	"context"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/warehouse/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/api"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	wmsv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/wms/v1"
)

// Handler implements WarehouseServiceHandler.
type Handler struct {
	zoneCmd domain.WarehouseZoneCommandPort
	zoneQry domain.WarehouseZoneQueryPort
	locCmd  domain.WarehouseLocationCommandPort
	locQry  domain.WarehouseLocationQueryPort
}

func NewHandler(
	zoneCmd domain.WarehouseZoneCommandPort,
	zoneQry domain.WarehouseZoneQueryPort,
	locCmd domain.WarehouseLocationCommandPort,
	locQry domain.WarehouseLocationQueryPort,
) *Handler {
	return &Handler{zoneCmd: zoneCmd, zoneQry: zoneQry, locCmd: locCmd, locQry: locQry}
}

// ── WarehouseService ──────────────────────────────────────────────────────────

func (h *Handler) AllWarehouses(
	ctx context.Context,
	_ *connect.Request[wmsv1.AllWarehousesRequest],
) (*connect.Response[wmsv1.AllWarehousesResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	orgCode := cserver.OrgCodeFromCtx(ctx)

	return connect.NewResponse(&wmsv1.AllWarehousesResponse{
		Warehouses: []*wmsv1.Warehouse{
			{
				Id:   orgID,
				Name: orgCode,
				Code: orgCode,
			},
		},
	}), nil
}

// ── WarehouseZoneService ──────────────────────────────────────────────────────

func (h *Handler) CreateWarehouseZone(
	ctx context.Context,
	req *connect.Request[wmsv1.CreateWarehouseZoneRequest],
) (*connect.Response[wmsv1.CreateWarehouseZoneResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.zoneCmd.CreateWarehouseZone(ctx, domain.CreateWarehouseZoneInput{
		OrgID:        orgID,
		Name:         req.Msg.Name,
		Remark:       req.Msg.Remark,
		TotalRows:    req.Msg.TotalRows,
		TotalColumns: req.Msg.TotalColumns,
		TotalLevels:  req.Msg.TotalLevels,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.CreateWarehouseZoneResponse{WarehouseZone: toZoneMsg(out)})
}

func (h *Handler) UpdateWarehouseZone(
	ctx context.Context,
	req *connect.Request[wmsv1.UpdateWarehouseZoneRequest],
) (*connect.Response[wmsv1.UpdateWarehouseZoneResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.zoneCmd.UpdateWarehouseZone(ctx, domain.UpdateWarehouseZoneInput{
		ID:           req.Msg.Id,
		OrgID:        orgID,
		Name:         req.Msg.Name,
		Remark:       req.Msg.Remark,
		TotalRows:    req.Msg.TotalRows,
		TotalColumns: req.Msg.TotalColumns,
		TotalLevels:  req.Msg.TotalLevels,
		Version:      req.Msg.Version,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.UpdateWarehouseZoneResponse{WarehouseZone: toZoneMsg(out)})
}

func (h *Handler) DeleteWarehouseZone(
	ctx context.Context,
	req *connect.Request[wmsv1.DeleteWarehouseZoneRequest],
) (*connect.Response[wmsv1.DeleteWarehouseZoneResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	if err := h.zoneCmd.DeleteWarehouseZone(ctx, domain.DeleteWarehouseZoneInput{
		ID:      req.Msg.Id,
		OrgID:   orgID,
		Version: req.Msg.Version,
	}); err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.DeleteWarehouseZoneResponse{Success: true})
}

func (h *Handler) GetWarehouseZone(
	ctx context.Context,
	req *connect.Request[wmsv1.GetWarehouseZoneRequest],
) (*connect.Response[wmsv1.GetWarehouseZoneResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.zoneQry.GetWarehouseZone(ctx, req.Msg.Id, orgID)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.GetWarehouseZoneResponse{WarehouseZone: toZoneMsg(out)})
}

func (h *Handler) ListWarehouseZones(
	ctx context.Context,
	req *connect.Request[wmsv1.ListWarehouseZonesRequest],
) (*connect.Response[wmsv1.ListWarehouseZonesResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	input := req.Msg.Input
	var page, limit int32 = 1, 20
	if input != nil {
		if input.Page > 0 {
			page = input.Page
		}
		if input.Limit > 0 {
			limit = input.Limit
		}
	}
	offset := (page - 1) * limit

	list, total, err := h.zoneQry.ListWarehouseZones(ctx, domain.ListWarehouseZonesInput{
		OrgID:  orgID,
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}

	msgs := make([]*wmsv1.WarehouseZone, len(list))
	for i := range list {
		msgs[i] = toZoneMsg(&list[i])
	}
	return api.ResOK(&wmsv1.ListWarehouseZonesResponse{
		WarehouseZones: msgs,
		Total:          total,
	})
}

func (h *Handler) ExportWarehouseZones(
	ctx context.Context,
	_ *connect.Request[wmsv1.ExportWarehouseZonesRequest],
) (*connect.Response[wmsv1.ExportWarehouseZonesResponse], error) {
	return api.ResOK(&wmsv1.ExportWarehouseZonesResponse{})
}

func toZoneMsg(wz *domain.WarehouseZoneOutput) *wmsv1.WarehouseZone {
	if wz == nil {
		return nil
	}
	return &wmsv1.WarehouseZone{
		Id:           wz.ID,
		OrgId:        wz.OrgID,
		Name:         wz.Name,
		Code:         wz.Code,
		Remark:       wz.Remark,
		TotalRows:    wz.TotalRows,
		TotalColumns: wz.TotalColumns,
		TotalLevels:  wz.TotalLevels,
		CreatedAt:    timestamppb.New(wz.CreatedAt),
		UpdatedAt:    timestamppb.New(wz.UpdatedAt),
	}
}

// ── WarehouseLocationService ──────────────────────────────────────────────────

func (h *Handler) CreateWarehouseLocation(
	ctx context.Context,
	req *connect.Request[wmsv1.CreateWarehouseLocationRequest],
) (*connect.Response[wmsv1.CreateWarehouseLocationResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.locCmd.CreateWarehouseLocation(ctx, domain.CreateWarehouseLocationInput{
		OrgID:           orgID,
		WarehouseZoneID: req.Msg.WarehouseZoneId,
		Name:            req.Msg.Name,
		RowNo:           req.Msg.RowNo,
		ColumnNo:        req.Msg.ColumnNo,
		LevelNo:         req.Msg.LevelNo,
		Remark:          req.Msg.Remark,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.CreateWarehouseLocationResponse{WarehouseLocation: toLocationMsg(out)})
}

func (h *Handler) UpdateWarehouseLocation(
	ctx context.Context,
	req *connect.Request[wmsv1.UpdateWarehouseLocationRequest],
) (*connect.Response[wmsv1.UpdateWarehouseLocationResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.locCmd.UpdateWarehouseLocation(ctx, domain.UpdateWarehouseLocationInput{
		ID:       req.Msg.Id,
		OrgID:    orgID,
		Name:     req.Msg.Name,
		RowNo:    req.Msg.RowNo,
		ColumnNo: req.Msg.ColumnNo,
		LevelNo:  req.Msg.LevelNo,
		Remark:   req.Msg.Remark,
		Version:  req.Msg.Version,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.UpdateWarehouseLocationResponse{WarehouseLocation: toLocationMsg(out)})
}

func (h *Handler) DeleteWarehouseLocation(
	ctx context.Context,
	req *connect.Request[wmsv1.DeleteWarehouseLocationRequest],
) (*connect.Response[wmsv1.DeleteWarehouseLocationResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	if err := h.locCmd.DeleteWarehouseLocation(ctx, domain.DeleteWarehouseLocationInput{
		ID:      req.Msg.Id,
		OrgID:   orgID,
		Version: req.Msg.Version,
	}); err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.DeleteWarehouseLocationResponse{Success: true})
}

func (h *Handler) GetWarehouseLocation(
	ctx context.Context,
	req *connect.Request[wmsv1.GetWarehouseLocationRequest],
) (*connect.Response[wmsv1.GetWarehouseLocationResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.locQry.GetWarehouseLocation(ctx, req.Msg.Id, orgID)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.GetWarehouseLocationResponse{WarehouseLocation: toLocationMsg(out)})
}

func (h *Handler) ListWarehouseLocations(
	ctx context.Context,
	req *connect.Request[wmsv1.ListWarehouseLocationsRequest],
) (*connect.Response[wmsv1.ListWarehouseLocationsResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	input := req.Msg.Input
	var page, limit int32 = 1, 20
	if input != nil {
		if input.Page > 0 {
			page = input.Page
		}
		if input.Limit > 0 {
			limit = input.Limit
		}
	}
	offset := (page - 1) * limit

	list, total, err := h.locQry.ListWarehouseLocations(ctx, domain.ListWarehouseLocationsInput{
		OrgID:           orgID,
		WarehouseZoneID: req.Msg.WarehouseZoneId,
		Limit:           limit,
		Offset:          offset,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}

	msgs := make([]*wmsv1.WarehouseLocation, len(list))
	for i := range list {
		msgs[i] = toLocationMsg(&list[i])
	}
	return api.ResOK(&wmsv1.ListWarehouseLocationsResponse{
		WarehouseLocations: msgs,
		Total:              total,
	})
}

func (h *Handler) ExportWarehouseLocations(
	ctx context.Context,
	_ *connect.Request[wmsv1.ExportWarehouseLocationsRequest],
) (*connect.Response[wmsv1.ExportWarehouseLocationsResponse], error) {
	return api.ResOK(&wmsv1.ExportWarehouseLocationsResponse{})
}

func toLocationMsg(wl *domain.WarehouseLocationOutput) *wmsv1.WarehouseLocation {
	if wl == nil {
		return nil
	}
	return &wmsv1.WarehouseLocation{
		Id:              wl.ID,
		OrgId:           wl.OrgID,
		WarehouseZoneId: wl.WarehouseZoneID,
		Name:            wl.Name,
		Code:            wl.Code,
		RowNo:           wl.RowNo,
		ColumnNo:        wl.ColumnNo,
		LevelNo:         wl.LevelNo,
		Remark:          wl.Remark,
		CreatedAt:       timestamppb.New(wl.CreatedAt),
		UpdatedAt:       timestamppb.New(wl.UpdatedAt),
	}
}
