package transport

import (
	"context"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/vtuanjsorg/monorepo/libs/go/api"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/domain"
	"github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/usecase"
	iamv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/iam/v1"
	"github.com/vtuanjsorg/monorepo/libs/gobuf/iam/v1/iamv1connect"
)

type Handler struct {
	cmd *usecase.Command
	qry *usecase.Query
}

var _ iamv1connect.FeatureFlagServiceHandler = (*Handler)(nil)

func NewHandler(cmd *usecase.Command, qry *usecase.Query) *Handler {
	return &Handler{cmd: cmd, qry: qry}
}

// ── helpers ────────────────────────────────────────────────────────

func toFeatureFlagMsg(f *domain.FeatureFlag, orgIDs []string) *iamv1.FeatureFlagMessage {
	msg := &iamv1.FeatureFlagMessage{
		Id:        f.ID,
		Name:      f.Name,
		Enabled:   f.Enabled,
		Inverse:   f.Inverse,
		OrgIds:    orgIDs,
		CreatedAt: timestamppb.New(f.CreatedAt),
		UpdatedAt: api.NulableTimeToProto(f.UpdatedAt),
	}
	if f.Description != nil {
		msg.Description = *f.Description
	}
	return msg
}

func toOrgOptionMsg(o domain.OrgOption) *iamv1.FeatureFlagOrgOption {
	return &iamv1.FeatureFlagOrgOption{
		Id:       o.ID,
		Name:     o.Name,
		Selected: o.Selected,
	}
}

// ── RPCs ───────────────────────────────────────────────────────────

func (h *Handler) UpdateFeatureFlag(
	ctx context.Context,
	req *connect.Request[iamv1.UpdateFeatureFlagRequest],
) (*connect.Response[iamv1.UpdateFeatureFlagResponse], error) {
	flag, err := h.cmd.UpdateFeatureFlag(ctx, domain.UpdateFeatureFlagInput{
		ID:          req.Msg.Id,
		Description: req.Msg.Description,
		Enabled:     req.Msg.Enabled,
		Inverse:     req.Msg.Inverse,
		OrgIDs:      req.Msg.OrgIds,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	orgIDs, err := h.qry.GetFeatureFlagOrgIDs(ctx, flag.ID)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.UpdateFeatureFlagResponse{FeatureFlag: toFeatureFlagMsg(flag, orgIDs)})
}

func (h *Handler) GetFeatureFlag(
	ctx context.Context,
	req *connect.Request[iamv1.GetFeatureFlagRequest],
) (*connect.Response[iamv1.GetFeatureFlagResponse], error) {
	flag, err := h.qry.GetFeatureFlag(ctx, req.Msg.Id)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	orgIDs, err := h.qry.GetFeatureFlagOrgIDs(ctx, flag.ID)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.GetFeatureFlagResponse{FeatureFlag: toFeatureFlagMsg(flag, orgIDs)})
}

func (h *Handler) ListFeatureFlags(
	ctx context.Context,
	req *connect.Request[iamv1.ListFeatureFlagsRequest],
) (*connect.Response[iamv1.ListFeatureFlagsResponse], error) {
	offset, limit, cursor := api.PaginateRequest(req.Msg.Pagination)
	result, err := h.qry.ListFeatureFlags(ctx, domain.ListFeatureFlagsInput{
		Offset: offset,
		Limit:  limit,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	msgs := make([]*iamv1.FeatureFlagMessage, len(result.Items))
	for i := range result.Items {
		orgIDs, err := h.qry.GetFeatureFlagOrgIDs(ctx, result.Items[i].ID)
		if err != nil {
			return nil, api.NewRPCError(err)
		}
		msgs[i] = toFeatureFlagMsg(&result.Items[i], orgIDs)
	}
	return api.ResOK(&iamv1.ListFeatureFlagsResponse{
		FeatureFlags: msgs,
		Pagination:   api.PaginationResponse(result.Total, offset, limit, cursor),
	})
}

func (h *Handler) ListOrgs(
	ctx context.Context,
	req *connect.Request[iamv1.ListOrgsRequest],
) (*connect.Response[iamv1.ListOrgsResponse], error) {
	offset, limit, cursor := api.PaginateRequest(req.Msg.Pagination)
	result, err := h.qry.ListOrgs(ctx, domain.ListOrgsInput{
		FeatureFlagID: req.Msg.FeatureFlagId,
		Offset:        offset,
		Limit:         limit,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	orgs := make([]*iamv1.FeatureFlagOrgOption, len(result.Items))
	for i := range result.Items {
		orgs[i] = toOrgOptionMsg(result.Items[i])
	}
	return api.ResOK(&iamv1.ListOrgsResponse{
		Orgs:       orgs,
		Pagination: api.PaginationResponse(result.Total, offset, limit, cursor),
	})
}

func (h *Handler) AddFeatureFlagOrgs(
	ctx context.Context,
	req *connect.Request[iamv1.AddFeatureFlagOrgsRequest],
) (*connect.Response[iamv1.AddFeatureFlagOrgsResponse], error) {
	flag, err := h.cmd.AddFeatureFlagOrgs(ctx, req.Msg.FeatureFlagId, req.Msg.OrgIds)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	orgIDs, err := h.qry.GetFeatureFlagOrgIDs(ctx, flag.ID)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.AddFeatureFlagOrgsResponse{FeatureFlag: toFeatureFlagMsg(flag, orgIDs)})
}

func (h *Handler) RemoveFeatureFlagOrgs(
	ctx context.Context,
	req *connect.Request[iamv1.RemoveFeatureFlagOrgsRequest],
) (*connect.Response[iamv1.RemoveFeatureFlagOrgsResponse], error) {
	flag, err := h.cmd.RemoveFeatureFlagOrgs(ctx, req.Msg.FeatureFlagId, req.Msg.OrgIds)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	orgIDs, err := h.qry.GetFeatureFlagOrgIDs(ctx, flag.ID)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.RemoveFeatureFlagOrgsResponse{FeatureFlag: toFeatureFlagMsg(flag, orgIDs)})
}

func (h *Handler) IsFeatureEnabled(
	ctx context.Context,
	req *connect.Request[iamv1.IsFeatureEnabledRequest],
) (*connect.Response[iamv1.IsFeatureEnabledResponse], error) {
	enabled, err := h.qry.IsFeatureEnabled(ctx, req.Msg.Name, req.Msg.OrgId)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.IsFeatureEnabledResponse{Enabled: enabled})
}

func (h *Handler) GetAllOrgsForFlag(
	ctx context.Context,
	req *connect.Request[iamv1.GetAllOrgsForFlagRequest],
) (*connect.Response[iamv1.GetAllOrgsForFlagResponse], error) {
	result, err := h.qry.GetAllOrgsForFlag(ctx, req.Msg.FeatureFlagId)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	orgs := make([]*iamv1.OrgItem, len(result.Items))
	for i, o := range result.Items {
		orgs[i] = &iamv1.OrgItem{Id: o.ID, Name: o.Name}
	}
	return api.ResOK(&iamv1.GetAllOrgsForFlagResponse{Orgs: orgs})
}
