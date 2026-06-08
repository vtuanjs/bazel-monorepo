package transport

import (
	"context"

	"connectrpc.com/connect"
	"github.com/vtuanjsorg/monorepo/libs/go/api"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
	ocapp "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/usecase"
	iamv1 "github.com/vtuanjsorg/monorepo/libs/go/buf/iam/v1"
)

// Handler implements the OrgConfigService ConnectRPC handler.
type Handler struct {
	cmd *ocapp.Command
	qry *ocapp.Query
}

func NewHandler(cmd *ocapp.Command, qry *ocapp.Query) *Handler {
	return &Handler{cmd: cmd, qry: qry}
}

// ── helpers ────────────────────────────────────────────────────────

func toOrgConfigMsg(c *domain.OrgConfig) *iamv1.OrgConfigMessage {
	msg := &iamv1.OrgConfigMessage{
		Id:        c.ID,
		OrgId:     c.OrgID,
		Key:       c.KeyName,
		Value:     c.Value,
		CreatedAt: c.CreatedAt.String(),
	}
	if c.UpdatedAt != nil {
		msg.UpdatedAt = c.UpdatedAt.String()
	}
	return msg
}

func paginationResponse(total, skip, limit int) *iamv1.PaginationResponse {
	return &iamv1.PaginationResponse{
		Total: int32(total),
		Skip:  int32(skip),
		Limit: int32(limit),
	}
}

// ── RPCs ───────────────────────────────────────────────────────────

func (h *Handler) SetOrgConfig(
	ctx context.Context,
	req *connect.Request[iamv1.SetOrgConfigRequest],
) (*connect.Response[iamv1.SetOrgConfigResponse], error) {
	cfg, err := h.cmd.SetOrgConfig(ctx, domain.SetOrgConfigInput{
		OrgID: req.Msg.OrgId,
		Key:   req.Msg.Key,
		Value: req.Msg.Value,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.SetOrgConfigResponse{Config: toOrgConfigMsg(cfg)})
}

func (h *Handler) DeleteOrgConfig(
	ctx context.Context,
	req *connect.Request[iamv1.DeleteOrgConfigRequest],
) (*connect.Response[iamv1.DeleteOrgConfigResponse], error) {
	cfg, err := h.cmd.DeleteOrgConfig(ctx, req.Msg.OrgId, req.Msg.Key)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.DeleteOrgConfigResponse{Config: toOrgConfigMsg(cfg)})
}

func (h *Handler) GetOrgConfig(
	ctx context.Context,
	req *connect.Request[iamv1.GetOrgConfigRequest],
) (*connect.Response[iamv1.GetOrgConfigResponse], error) {
	cfg, err := h.qry.GetOrgConfig(ctx, req.Msg.OrgId, req.Msg.Key)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.GetOrgConfigResponse{Config: toOrgConfigMsg(cfg)})
}

func (h *Handler) ListOrgConfigs(
	ctx context.Context,
	req *connect.Request[iamv1.ListOrgConfigsRequest],
) (*connect.Response[iamv1.ListOrgConfigsResponse], error) {
	var skip, limit int
	if p := req.Msg.Pagination; p != nil {
		limit = int(p.Limit)
		if p.Skip > 0 {
			skip = int(p.Skip)
		} else if p.Page > 1 {
			skip = int(p.Page-1) * limit
		}
	}
	if limit <= 0 {
		limit = 50
	}
	result, err := h.qry.ListOrgConfigs(ctx, domain.ListOrgConfigsInput{
		OrgID: req.Msg.OrgId,
		Skip:  skip,
		Limit: limit,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	msgs := make([]*iamv1.OrgConfigMessage, len(result.Items))
	for i := range result.Items {
		msgs[i] = toOrgConfigMsg(&result.Items[i])
	}
	return api.ResOK(&iamv1.ListOrgConfigsResponse{
		Configs:    msgs,
		Pagination: paginationResponse(result.Total, skip, limit),
	})
}
