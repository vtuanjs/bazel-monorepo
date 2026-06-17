package transport

import (
	"context"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/vtuanjsorg/monorepo/libs/go/api"
	"github.com/vtuanjsorg/monorepo/libs/go/val"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
	iamv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/iam/v1"
)

// Handler implements the OrgConfigService ConnectRPC handler.
type Handler struct {
	cmd domain.OrgConfigCommandPort
	qry domain.OrgConfigQueryPort
}

func NewHandler(cmd domain.OrgConfigCommandPort, qry domain.OrgConfigQueryPort) *Handler {
	return &Handler{cmd: cmd, qry: qry}
}

// ── helpers ────────────────────────────────────────────────────────

func toOrgConfigMsg(c *domain.OrgConfig) *iamv1.OrgConfigMessage {
	return &iamv1.OrgConfigMessage{
		Id:        c.ID,
		OrgId:     c.OrgID,
		KeyId:     c.KeyName,
		Value:     c.Value,
		CreatedAt: timestamppb.New(c.CreatedAt),
		UpdatedAt: val.TimeProto(c.UpdatedAt),
	}
}

func toOrgConfigEntry(e *domain.OrgConfigEntry) *iamv1.OrgConfigEntry {
	return &iamv1.OrgConfigEntry{
		OrgId: e.OrgID,
		KeyId: e.KeyName,
		Value: e.Value,
	}
}

// ── RPCs ───────────────────────────────────────────────────────────

func (h *Handler) SetOrgConfig(
	ctx context.Context,
	req *connect.Request[iamv1.SetOrgConfigRequest],
) (*connect.Response[iamv1.SetOrgConfigResponse], error) {
	cfg, err := h.cmd.SetOrgConfig(ctx, domain.SetOrgConfigInput{
		OrgID: req.Msg.OrgId,
		Key:   req.Msg.KeyId,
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
	cfg, err := h.cmd.DeleteOrgConfig(ctx, req.Msg.OrgId, req.Msg.KeyId)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.DeleteOrgConfigResponse{Config: toOrgConfigMsg(cfg)})
}

func (h *Handler) GetOrgConfig(
	ctx context.Context,
	req *connect.Request[iamv1.GetOrgConfigRequest],
) (*connect.Response[iamv1.GetOrgConfigResponse], error) {
	cfg, err := h.qry.GetOrgConfig(ctx, req.Msg.OrgId, req.Msg.KeyId)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.GetOrgConfigResponse{Config: toOrgConfigMsg(cfg)})
}

func (h *Handler) ListOrgConfigs(
	ctx context.Context,
	req *connect.Request[iamv1.ListOrgConfigsRequest],
) (*connect.Response[iamv1.ListOrgConfigsResponse], error) {
	skip, limit, offset := api.PaginateRequest(req.Msg.Pagination)
	result, err := h.qry.ListOrgConfigs(ctx, domain.ListOrgConfigsInput{
		OrgID: req.Msg.OrgId,
		Key:   req.Msg.KeyId,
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
		Pagination: api.PaginationResponse(result.Total, skip, limit, offset),
	})
}

func toConfigKeyMsg(c *domain.ConfigKeySummary) *iamv1.ConfigKeyMessage {
	msg := &iamv1.ConfigKeyMessage{
		Id:              c.ID,
		Name:            c.Name,
		ValueType:       c.ValueType,
		TotalOrgConfigs: c.TotalOrgConfigs,
	}
	if c.Description != nil {
		msg.Description = c.Description
	}
	return msg
}

func (h *Handler) ListConfigs(
	ctx context.Context,
	req *connect.Request[iamv1.ListConfigsRequest],
) (*connect.Response[iamv1.ListConfigsResponse], error) {
	skip, limit, offset := api.PaginateRequest(req.Msg.Pagination)
	result, err := h.qry.ListConfigs(ctx, domain.ListConfigsInput{
		Skip:  skip,
		Limit: limit,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	msgs := make([]*iamv1.ConfigKeyMessage, len(result.Items))
	for i := range result.Items {
		msgs[i] = toConfigKeyMsg(&result.Items[i])
	}
	return api.ResOK(&iamv1.ListConfigsResponse{
		Configs:    msgs,
		Pagination: api.PaginationResponse(result.Total, skip, limit, offset),
	})
}

func (h *Handler) GetConfig(
	ctx context.Context,
	req *connect.Request[iamv1.GetConfigRequest],
) (*connect.Response[iamv1.GetConfigResponse], error) {
	cfg, err := h.qry.GetConfig(ctx, req.Msg.KeyId)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.GetConfigResponse{Config: toConfigKeyMsg(cfg)})
}

func (h *Handler) ListAllOrgConfigs(
	ctx context.Context,
	req *connect.Request[iamv1.ListAllOrgConfigsRequest],
) (*connect.Response[iamv1.ListAllOrgConfigsResponse], error) {
	skip, limit, offset := api.PaginateRequest(req.Msg.Pagination)
	result, err := h.qry.ListAllOrgConfigs(ctx, domain.ListAllOrgConfigsInput{
		Skip:  skip,
		Limit: limit,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	msgs := make([]*iamv1.OrgConfigEntry, len(result.Items))
	for i := range result.Items {
		msgs[i] = toOrgConfigEntry(&result.Items[i])
	}
	return api.ResOK(&iamv1.ListAllOrgConfigsResponse{
		Configs:    msgs,
		Pagination: api.PaginationResponse(result.Total, skip, limit, offset),
	})
}
