package transport

import (
	"context"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/point/domain"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/point/usecase"
	"github.com/vtuanjsorg/monorepo/libs/go/api"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
	wmsv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/wms/v1"
)

type Handler struct {
	cmd *usecase.Command
	qry *usecase.Query
}

func NewHandler(cmd *usecase.Command, qry *usecase.Query) *Handler {
	return &Handler{cmd: cmd, qry: qry}
}

func (h *Handler) CreatePoint(
	ctx context.Context,
	req *connect.Request[wmsv1.CreatePointRequest],
) (*connect.Response[wmsv1.CreatePointResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.cmd.CreatePoint(ctx, domain.CreatePointInput{
		OrgID:     orgID,
		Name:      req.Msg.Name,
		Latitude:  val.PtrFloat64(req.Msg.Latitude),
		Longitude: val.PtrFloat64(req.Msg.Longitude),
		Address:   val.PtrStr(req.Msg.Address),
		Remark:    val.PtrStr(req.Msg.Remark),
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.CreatePointResponse{Point: toProto(out)})
}

func (h *Handler) UpdatePoint(
	ctx context.Context,
	req *connect.Request[wmsv1.UpdatePointRequest],
) (*connect.Response[wmsv1.UpdatePointResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.cmd.UpdatePoint(ctx, domain.UpdatePointInput{
		ID:        req.Msg.Id,
		OrgID:     orgID,
		Name:      req.Msg.Name,
		Latitude:  val.PtrFloat64(req.Msg.Latitude),
		Longitude: val.PtrFloat64(req.Msg.Longitude),
		Address:   val.PtrStr(req.Msg.Address),
		Remark:    val.PtrStr(req.Msg.Remark),
		Version:   req.Msg.Version,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.UpdatePointResponse{Point: toProto(out)})
}

func (h *Handler) DeletePoint(
	ctx context.Context,
	req *connect.Request[wmsv1.DeletePointRequest],
) (*connect.Response[wmsv1.DeletePointResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	if err := h.cmd.DeletePoint(ctx, domain.DeletePointInput{
		ID:      req.Msg.Id,
		OrgID:   orgID,
		Version: req.Msg.Version,
	}); err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.DeletePointResponse{Success: true})
}

func (h *Handler) GetPoint(
	ctx context.Context,
	req *connect.Request[wmsv1.GetPointRequest],
) (*connect.Response[wmsv1.GetPointResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.qry.GetPoint(ctx, req.Msg.Id, orgID)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.GetPointResponse{Point: toProto(out)})
}

func (h *Handler) ListPoints(
	ctx context.Context,
	req *connect.Request[wmsv1.ListPointsRequest],
) (*connect.Response[wmsv1.ListPointsResponse], error) {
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

	list, total, err := h.qry.ListPoints(ctx, domain.ListPointsInput{
		OrgID:  orgID,
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}

	msgs := make([]*wmsv1.Point, len(list))
	for i := range list {
		msgs[i] = toProto(&list[i])
	}
	return api.ResOK(&wmsv1.ListPointsResponse{
		Points: msgs,
		Total:  total,
	})
}

func (h *Handler) ExportPoints(
	ctx context.Context,
	_ *connect.Request[wmsv1.ExportPointsRequest],
) (*connect.Response[wmsv1.ExportPointsResponse], error) {
	return api.ResOK(&wmsv1.ExportPointsResponse{})
}

func toProto(p *domain.PointOutput) *wmsv1.Point {
	if p == nil {
		return nil
	}
	return &wmsv1.Point{
		Id:        p.ID,
		OrgId:     p.OrgID,
		Name:      p.Name,
		Code:      p.Code,
		Latitude:  p.Latitude,
		Longitude: p.Longitude,
		Address:   p.Address,
		Remark:    p.Remark,
		CreatedAt: timestamppb.New(p.CreatedAt),
		UpdatedAt: timestamppb.New(p.UpdatedAt),
	}
}
