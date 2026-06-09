package transport

import (
	"context"

	"connectrpc.com/connect"
	"github.com/vtuanjsorg/monorepo/libs/go/api"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/domain"
	ffapp "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/usecase"
	iamv1 "github.com/vtuanjsorg/monorepo/libs/go/buf/iam/v1"
	"github.com/vtuanjsorg/monorepo/libs/go/buf/iam/v1/iamv1connect"
)

type Handler struct {
	cmd *ffapp.Command
	qry *ffapp.Query
}

var _ iamv1connect.FeatureFlagServiceHandler = (*Handler)(nil)

func NewHandler(cmd *ffapp.Command, qry *ffapp.Query) *Handler {
	return &Handler{cmd: cmd, qry: qry}
}

// ── helpers ────────────────────────────────────────────────────────

func toFeatureFlagMsg(f *domain.FeatureFlag, orgIDs []string) *iamv1.FeatureFlagMessage {
	msg := &iamv1.FeatureFlagMessage{
		Id:            f.ID,
		Name:          f.Name,
		Enabled:       f.Enabled,
		OrgPercentage: int32(f.OrgPercentage),
		OrgIds:        orgIDs,
		CreatedAt:     f.CreatedAt.String(),
	}
	if f.Description != nil {
		msg.Description = *f.Description
	}
	if f.UpdatedAt != nil {
		msg.UpdatedAt = f.UpdatedAt.String()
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

func (h *Handler) UpdateFeatureFlag(
	ctx context.Context,
	req *connect.Request[iamv1.UpdateFeatureFlagRequest],
) (*connect.Response[iamv1.UpdateFeatureFlagResponse], error) {
	flag, err := h.cmd.UpdateFeatureFlag(ctx, domain.UpdateFeatureFlagInput{
		ID:            req.Msg.Id,
		Description:   req.Msg.Description,
		Enabled:       req.Msg.Enabled,
		OrgPercentage: req.Msg.OrgPercentage,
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
	result, err := h.qry.ListFeatureFlags(ctx, domain.ListFeatureFlagsInput{
		Skip:  skip,
		Limit: limit,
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
		Pagination:   paginationResponse(result.Total, skip, limit),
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
