package transport

import (
	"context"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/label/domain"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/label/usecase"
	"github.com/vtuanjsorg/monorepo/libs/go/api"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	wmsv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/wms/v1"
)

type Handler struct {
	cmd *usecase.Command
	qry *usecase.Query
}

func NewHandler(cmd *usecase.Command, qry *usecase.Query) *Handler {
	return &Handler{cmd: cmd, qry: qry}
}

func (h *Handler) CreateLabel(
	ctx context.Context,
	req *connect.Request[wmsv1.CreateLabelRequest],
) (*connect.Response[wmsv1.CreateLabelResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	var color, remark *string
	if req.Msg.Color != "" {
		c := req.Msg.Color
		color = &c
	}
	if req.Msg.Remark != "" {
		r := req.Msg.Remark
		remark = &r
	}
	out, err := h.cmd.CreateLabel(ctx, domain.CreateLabelInput{
		OrgID:  orgID,
		Name:   req.Msg.Name,
		Color:  color,
		Remark: remark,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.CreateLabelResponse{Label: toProto(out)})
}

func (h *Handler) UpdateLabel(
	ctx context.Context,
	req *connect.Request[wmsv1.UpdateLabelRequest],
) (*connect.Response[wmsv1.UpdateLabelResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	var color, remark *string
	if req.Msg.Color != "" {
		c := req.Msg.Color
		color = &c
	}
	if req.Msg.Remark != "" {
		r := req.Msg.Remark
		remark = &r
	}
	out, err := h.cmd.UpdateLabel(ctx, domain.UpdateLabelInput{
		ID:      req.Msg.Id,
		OrgID:   orgID,
		Name:    req.Msg.Name,
		Color:   color,
		Remark:  remark,
		Version: req.Msg.Version,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.UpdateLabelResponse{Label: toProto(out)})
}

func (h *Handler) DeleteLabel(
	ctx context.Context,
	req *connect.Request[wmsv1.DeleteLabelRequest],
) (*connect.Response[wmsv1.DeleteLabelResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	if err := h.cmd.DeleteLabel(ctx, domain.DeleteLabelInput{
		ID:      req.Msg.Id,
		OrgID:   orgID,
		Version: req.Msg.Version,
	}); err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.DeleteLabelResponse{Success: true})
}

func (h *Handler) GetLabel(
	ctx context.Context,
	req *connect.Request[wmsv1.GetLabelRequest],
) (*connect.Response[wmsv1.GetLabelResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.qry.GetLabel(ctx, req.Msg.Id, orgID)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.GetLabelResponse{Label: toProto(out)})
}

func (h *Handler) ListLabels(
	ctx context.Context,
	req *connect.Request[wmsv1.ListLabelsRequest],
) (*connect.Response[wmsv1.ListLabelsResponse], error) {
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

	list, total, err := h.qry.ListLabels(ctx, domain.ListLabelsInput{
		OrgID:  orgID,
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}

	msgs := make([]*wmsv1.Label, len(list))
	for i := range list {
		msgs[i] = toProto(&list[i])
	}
	return api.ResOK(&wmsv1.ListLabelsResponse{
		Labels: msgs,
		Total:  total,
	})
}

func (h *Handler) ExportLabels(
	ctx context.Context,
	_ *connect.Request[wmsv1.ExportLabelsRequest],
) (*connect.Response[wmsv1.ExportLabelsResponse], error) {
	return api.ResOK(&wmsv1.ExportLabelsResponse{})
}

func toProto(l *domain.LabelOutput) *wmsv1.Label {
	if l == nil {
		return nil
	}
	return &wmsv1.Label{
		Id:        l.ID,
		OrgId:     l.OrgID,
		Name:      l.Name,
		Code:      l.Code,
		Color:     l.Color,
		Remark:    l.Remark,
		CreatedAt: timestamppb.New(l.CreatedAt),
		UpdatedAt: timestamppb.New(l.UpdatedAt),
	}
}
