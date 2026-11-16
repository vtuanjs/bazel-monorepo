package transport

import (
	"context"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/domain"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/usecase"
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

func (h *Handler) CreateMetadata(
	ctx context.Context,
	req *connect.Request[wmsv1.CreateMetadataRequest],
) (*connect.Response[wmsv1.CreateMetadataResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.cmd.CreateMetadata(ctx, domain.CreateMetadataInput{
		OrgID:    orgID,
		Vi:       req.Msg.Vi,
		En:       req.Msg.En,
		Type:     domain.Type(req.Msg.Type),
		Abr:      optionalStr(req.Msg.Abr),
		Priority: optionalInt32(req.Msg.Priority),
		Group:    optionalStr(req.Msg.Group),
		Extra:    optionalBytes(req.Msg.Extra),
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.CreateMetadataResponse{Metadata: toProto(out)})
}

func (h *Handler) UpdateMetadata(
	ctx context.Context,
	req *connect.Request[wmsv1.UpdateMetadataRequest],
) (*connect.Response[wmsv1.UpdateMetadataResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.cmd.UpdateMetadata(ctx, domain.UpdateMetadataInput{
		ID:       req.Msg.Id,
		OrgID:    orgID,
		Vi:       req.Msg.Vi,
		En:       req.Msg.En,
		Abr:      optionalStr(req.Msg.Abr),
		Priority: optionalInt32(req.Msg.Priority),
		Group:    optionalStr(req.Msg.Group),
		Extra:    optionalBytes(req.Msg.Extra),
		Version:  req.Msg.Version,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.UpdateMetadataResponse{Metadata: toProto(out)})
}

func (h *Handler) DeleteMetadata(
	ctx context.Context,
	req *connect.Request[wmsv1.DeleteMetadataRequest],
) (*connect.Response[wmsv1.DeleteMetadataResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	if err := h.cmd.DeleteMetadata(ctx, domain.DeleteMetadataInput{
		ID:      req.Msg.Id,
		OrgID:   orgID,
		Version: req.Msg.Version,
	}); err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.DeleteMetadataResponse{Success: true})
}

func (h *Handler) GetMetadata(
	ctx context.Context,
	req *connect.Request[wmsv1.GetMetadataRequest],
) (*connect.Response[wmsv1.GetMetadataResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.qry.GetMetadata(ctx, req.Msg.Id, orgID)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.GetMetadataResponse{Metadata: toProto(out)})
}

func (h *Handler) ListMetadata(
	ctx context.Context,
	req *connect.Request[wmsv1.ListMetadataRequest],
) (*connect.Response[wmsv1.ListMetadataResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)

	var search string
	var page, limit int32 = 1, 20
	if input := req.Msg.Input; input != nil {
		search = input.Search
		if input.Page > 0 {
			page = input.Page
		}
		if input.Limit > 0 {
			limit = input.Limit
		}
	}

	list, total, err := h.qry.ListMetadata(ctx, domain.ListMetadataInput{
		OrgID:  orgID,
		Search: search,
		Type:   filterType(req.Msg.Filter),
		Limit:  limit,
		Offset: (page - 1) * limit,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}

	msgs := make([]*wmsv1.Metadata, len(list))
	for i := range list {
		msgs[i] = toProto(&list[i])
	}
	return api.ResOK(&wmsv1.ListMetadataResponse{Metadata: msgs, Total: total})
}

func (h *Handler) AllMetadata(
	ctx context.Context,
	req *connect.Request[wmsv1.AllMetadataRequest],
) (*connect.Response[wmsv1.AllMetadataResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	list, err := h.qry.AllMetadata(ctx, domain.AllMetadataInput{
		OrgID:  orgID,
		Search: req.Msg.Search,
		Type:   filterType(req.Msg.Filter),
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}

	msgs := make([]*wmsv1.Metadata, len(list))
	for i := range list {
		msgs[i] = toProto(&list[i])
	}
	return api.ResOK(&wmsv1.AllMetadataResponse{Metadata: msgs})
}

func (h *Handler) ResyncMetadata(
	ctx context.Context,
	_ *connect.Request[wmsv1.ResyncMetadataRequest],
) (*connect.Response[wmsv1.ResyncMetadataResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	created, err := h.cmd.ResyncMetadata(ctx, domain.ResyncMetadataInput{OrgID: orgID})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.ResyncMetadataResponse{Created: created})
}

func filterType(f *wmsv1.MetadataFilter) *domain.Type {
	if f == nil || f.Type == "" {
		return nil
	}
	t := domain.Type(f.Type)
	return &t
}

func optionalStr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func optionalInt32(v int32) *int32 {
	if v == 0 {
		return nil
	}
	return &v
}

func optionalBytes(b []byte) *[]byte {
	if len(b) == 0 {
		return nil
	}
	return &b
}

func toProto(m *domain.MetadataOutput) *wmsv1.Metadata {
	if m == nil {
		return nil
	}
	return &wmsv1.Metadata{
		Id:        m.ID,
		OrgId:     m.OrgID,
		Vi:        m.Vi,
		En:        m.En,
		Type:      m.Type,
		System:    m.System,
		Abr:       m.Abr,
		Priority:  m.Priority,
		Group:     m.Group,
		No:        m.No,
		Extra:     m.Extra,
		IsUsed:    m.IsUsed,
		CreatedAt: timestamppb.New(m.CreatedAt),
		UpdatedAt: timestamppb.New(m.UpdatedAt),
		Version:   m.Version,
	}
}
