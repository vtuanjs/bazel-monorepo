package transport

import (
	"context"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/unit_load/domain"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/unit_load/usecase"
	"github.com/vtuanjsorg/monorepo/libs/go/api"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	wmsv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/wms/v1"
)

// Handler implements wmsv1connect.UnitLoadServiceHandler.
type Handler struct {
	cmd *usecase.Command
	qry *usecase.Query
}

// NewHandler creates a new unit load transport handler.
func NewHandler(cmd *usecase.Command, qry *usecase.Query) *Handler {
	return &Handler{cmd: cmd, qry: qry}
}

func (h *Handler) CreateUnitLoads(
	ctx context.Context,
	req *connect.Request[wmsv1.CreateUnitLoadsRequest],
) (*connect.Response[wmsv1.CreateUnitLoadsResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.cmd.CreateUnitLoads(ctx, domain.CreateUnitLoadsInput{
		OrgID:    orgID,
		Quantity: req.Msg.Quantity,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	msgs := make([]*wmsv1.UnitLoad, len(out))
	for i, ul := range out {
		msgs[i] = toUnitLoadMsg(&ul)
	}
	return api.ResOK(&wmsv1.CreateUnitLoadsResponse{UnitLoads: msgs})
}

func (h *Handler) UpdateUnitLoad(
	ctx context.Context,
	req *connect.Request[wmsv1.UpdateUnitLoadRequest],
) (*connect.Response[wmsv1.UpdateUnitLoadResponse], error) {
	out, err := h.cmd.UpdateUnitLoad(ctx, domain.UpdateUnitLoadInput{
		ID:      req.Msg.Id,
		Status:  domain.UnitLoadStatus(req.Msg.Status.String()),
		Items:   req.Msg.Items,
		Version: req.Msg.Version,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.UpdateUnitLoadResponse{UnitLoad: toUnitLoadMsg(out)})
}

func (h *Handler) DeleteUnitLoad(
	ctx context.Context,
	req *connect.Request[wmsv1.DeleteUnitLoadRequest],
) (*connect.Response[wmsv1.DeleteUnitLoadResponse], error) {
	err := h.cmd.DeleteUnitLoad(ctx, domain.DeleteUnitLoadInput{
		ID:      req.Msg.Id,
		Version: req.Msg.Version,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.DeleteUnitLoadResponse{Success: true})
}

func (h *Handler) GetUnitLoad(
	ctx context.Context,
	req *connect.Request[wmsv1.GetUnitLoadRequest],
) (*connect.Response[wmsv1.GetUnitLoadResponse], error) {
	out, err := h.qry.GetByID(ctx, req.Msg.Id)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.GetUnitLoadResponse{UnitLoad: toUnitLoadMsg(out)})
}

func (h *Handler) ListUnitLoads(
	ctx context.Context,
	req *connect.Request[wmsv1.ListUnitLoadsRequest],
) (*connect.Response[wmsv1.ListUnitLoadsResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	input := domain.ListUnitLoadsInput{
		OrgID: orgID,
		Page:  req.Msg.Input.GetPage(),
		Limit: req.Msg.Input.GetLimit(),
	}
	if search := req.Msg.Input.GetSearch(); search != "" {
		input.Search = &search
	}
	if req.Msg.Status != wmsv1.UnitLoadStatus_UNIT_LOAD_STATUS_UNSPECIFIED {
		s := protoStatusToDomain(req.Msg.Status)
		input.Status = &s
	}

	uls, total, err := h.qry.List(ctx, input)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	msgs := make([]*wmsv1.UnitLoad, len(uls))
	for i, ul := range uls {
		msgs[i] = toUnitLoadMsg(&ul)
	}
	return api.ResOK(&wmsv1.ListUnitLoadsResponse{UnitLoads: msgs, Total: total})
}

func toUnitLoadMsg(ul *domain.UnitLoadOutput) *wmsv1.UnitLoad {
	return &wmsv1.UnitLoad{
		Id:        ul.ID,
		OrgId:     ul.OrgID,
		Code:      ul.Code,
		Status:    domainStatusToProto(ul.Status),
		Items:     ul.Items,
		Version:   ul.Version,
		CreatedAt: timestamppb.New(ul.CreatedAt),
		UpdatedAt: timestamppb.New(ul.UpdatedAt),
	}
}

func domainStatusToProto(s domain.UnitLoadStatus) wmsv1.UnitLoadStatus {
	switch s {
	case domain.StatusDraft:
		return wmsv1.UnitLoadStatus_UNIT_LOAD_STATUS_DRAFT
	case domain.StatusActive:
		return wmsv1.UnitLoadStatus_UNIT_LOAD_STATUS_ACTIVE
	case domain.StatusClosed:
		return wmsv1.UnitLoadStatus_UNIT_LOAD_STATUS_CLOSED
	default:
		return wmsv1.UnitLoadStatus_UNIT_LOAD_STATUS_UNSPECIFIED
	}
}

func protoStatusToDomain(s wmsv1.UnitLoadStatus) domain.UnitLoadStatus {
	switch s {
	case wmsv1.UnitLoadStatus_UNIT_LOAD_STATUS_DRAFT:
		return domain.StatusDraft
	case wmsv1.UnitLoadStatus_UNIT_LOAD_STATUS_ACTIVE:
		return domain.StatusActive
	case wmsv1.UnitLoadStatus_UNIT_LOAD_STATUS_CLOSED:
		return domain.StatusClosed
	default:
		return domain.StatusDraft
	}
}
