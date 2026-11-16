package transport

import (
	"context"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/vtuanjsorg/monorepo/libs/go/api"
	"github.com/vtuanjsorg/monorepo/libs/go/val"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	"github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/usecase"
	iamv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/iam/v1"
)

// Handler implements iamv1.OrganizationServiceServer for the ConnectRPC mux.
type Handler struct {
	cmd *usecase.Command
	qry *usecase.Query
}

func NewHandler(cmd *usecase.Command, qry *usecase.Query) *Handler {
	return &Handler{cmd: cmd, qry: qry}
}

// ── helpers ────────────────────────────────────────────────────────

// toOrgMsg converts a domain org to proto message.
func toOrgMsg(o *domain.Organization) *iamv1.OrganizationMessage {
	apps := o.Apps
	if apps == nil {
		apps = []string{}
	}
	return &iamv1.OrganizationMessage{
		Id:        o.ID,
		Code:      o.Code,
		Name:      o.Name,
		Locked:    o.Locked,
		CreatedAt: timestamppb.New(o.CreatedAt),
		LogoUrl:   val.DerefStr(o.LogoURL),
		Metadata:  val.DerefStr(o.Metadata),
		Address:   val.DerefStr(o.Address),
		OwnerId:   val.DerefStr(o.OwnerID),
		UpdatedAt: api.NulableTimeToProto(o.UpdatedAt),
		Apps:      apps,
	}
}

// toOrgRoleMsg converts a domain role to proto message.
func toOrgRoleMsg(r *domain.OrgRole) *iamv1.OrgRoleMessage {
	return &iamv1.OrgRoleMessage{
		Id:          r.ID,
		Name:        r.Name,
		AppId:       r.AppID,
		CreatedAt:   timestamppb.New(r.CreatedAt),
		Description: val.DerefStr(r.Description),
		UpdatedAt:   api.NulableTimeToProto(r.UpdatedAt),
	}
}

// toOrgMemberMsg converts a domain member to proto message.
func toOrgMemberMsg(m *domain.OrgMember) *iamv1.OrgMemberMessage {
	return &iamv1.OrgMemberMessage{
		Id:            m.ID,
		OrgId:         m.OrgID,
		UserId:        m.UserID,
		RoleIds:       m.RoleIDs,
		Disabled:      m.Disabled,
		CreatedAt:     timestamppb.New(m.CreatedAt),
		JobTitle:      val.DerefStr(m.JobTitle),
		IsMainContact: val.DerefBool(m.IsMainContact),
		UpdatedAt:     api.NulableTimeToProto(m.UpdatedAt),
		Email:         m.Email,
		Name:          m.Name,
	}
}

// toAppMsg converts a domain app to proto message.
func toAppMsg(a *domain.App) *iamv1.AppMessage {
	return &iamv1.AppMessage{
		Id:          a.ID,
		Description: val.DerefStr(a.Description),
	}
}

// ── Apps RPCs ──────────────────────────────────────────────────────

func (h *Handler) ListApps(
	ctx context.Context,
	_ *connect.Request[iamv1.ListAppsRequest],
) (*connect.Response[iamv1.ListAppsResponse], error) {
	apps, err := h.qry.ListApps(ctx)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	msgs := make([]*iamv1.AppMessage, len(apps))
	for i, a := range apps {
		msgs[i] = toAppMsg(a)
	}
	return api.ResOK(&iamv1.ListAppsResponse{Apps: msgs})
}

// ── Organization RPCs ──────────────────────────────────────────────

func (h *Handler) CreateOrganization(
	ctx context.Context,
	req *connect.Request[iamv1.CreateOrganizationRequest],
) (*connect.Response[iamv1.CreateOrganizationResponse], error) {
	org, err := h.cmd.CreateOrganization(ctx, domain.CreateOrganizationInput{
		Code:           req.Msg.Code,
		Name:           req.Msg.Name,
		LogoURL:        req.Msg.LogoUrl,
		Address:        req.Msg.Address,
		Metadata:       req.Msg.Metadata,
		AdminEmail:     req.Msg.AdminEmail,
		AdminFirstName: req.Msg.AdminFirstName,
		AdminLastName:  req.Msg.AdminLastName,
		Apps:           req.Msg.Apps,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.CreateOrganizationResponse{Organization: toOrgMsg(org)})
}

func (h *Handler) UpdateOrganization(
	ctx context.Context,
	req *connect.Request[iamv1.UpdateOrganizationRequest],
) (*connect.Response[iamv1.UpdateOrganizationResponse], error) {
	org, err := h.cmd.UpdateOrganization(ctx, domain.UpdateOrganizationInput{
		ID:       req.Msg.Id,
		Name:     req.Msg.Name,
		LogoURL:  req.Msg.LogoUrl,
		Address:  req.Msg.Address,
		Metadata: req.Msg.Metadata,
		Apps:     req.Msg.Apps,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.UpdateOrganizationResponse{Organization: toOrgMsg(org)})
}

func (h *Handler) DeleteOrganization(
	ctx context.Context,
	req *connect.Request[iamv1.DeleteOrganizationRequest],
) (*connect.Response[iamv1.DeleteOrganizationResponse], error) {
	org, err := h.cmd.DeleteOrganization(ctx, req.Msg.Id)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.DeleteOrganizationResponse{Organization: toOrgMsg(org)})
}

func (h *Handler) GetOrganization(
	ctx context.Context,
	req *connect.Request[iamv1.GetOrganizationRequest],
) (*connect.Response[iamv1.GetOrganizationResponse], error) {
	org, err := h.qry.GetOrganization(ctx, req.Msg.Id)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.GetOrganizationResponse{Organization: toOrgMsg(org)})
}

func (h *Handler) ListOrganizations(
	ctx context.Context,
	req *connect.Request[iamv1.ListOrganizationsRequest],
) (*connect.Response[iamv1.ListOrganizationsResponse], error) {
	offset, limit, cursor := api.PaginateRequest(req.Msg.Pagination)
	rows, total, err := h.qry.ListOrganizations(ctx, domain.ListOrganizationsInput{
		Offset: offset,
		Limit:  limit,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	msgs := make([]*iamv1.OrganizationMessage, len(rows))
	for i, row := range rows {
		msgs[i] = toOrgMsg(row)
	}
	return api.ResOK(&iamv1.ListOrganizationsResponse{
		Organizations: msgs,
		Pagination:    api.PaginationResponse(int(total), offset, limit, cursor),
	})
}

// ── OrgRole RPCs ───────────────────────────────────────────────────

func (h *Handler) CreateOrgRole(
	ctx context.Context,
	req *connect.Request[iamv1.CreateOrgRoleRequest],
) (*connect.Response[iamv1.CreateOrgRoleResponse], error) {
	role, err := h.cmd.CreateOrgRole(ctx, domain.CreateOrgRoleInput{
		Name:        req.Msg.Name,
		AppID:       req.Msg.AppId,
		Description: req.Msg.Description,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.CreateOrgRoleResponse{Role: toOrgRoleMsg(role)})
}

func (h *Handler) UpdateOrgRole(
	ctx context.Context,
	req *connect.Request[iamv1.UpdateOrgRoleRequest],
) (*connect.Response[iamv1.UpdateOrgRoleResponse], error) {
	role, err := h.cmd.UpdateOrgRole(ctx, domain.UpdateOrgRoleInput{
		RoleID:      req.Msg.RoleId,
		Name:        req.Msg.Name,
		Description: req.Msg.Description,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.UpdateOrgRoleResponse{Role: toOrgRoleMsg(role)})
}

func (h *Handler) DeleteOrgRole(
	ctx context.Context,
	req *connect.Request[iamv1.DeleteOrgRoleRequest],
) (*connect.Response[iamv1.DeleteOrgRoleResponse], error) {
	role, err := h.cmd.DeleteOrgRole(ctx, req.Msg.OrgId, req.Msg.RoleId)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.DeleteOrgRoleResponse{Role: toOrgRoleMsg(role)})
}

func (h *Handler) GetOrgRole(
	ctx context.Context,
	req *connect.Request[iamv1.GetOrgRoleRequest],
) (*connect.Response[iamv1.GetOrgRoleResponse], error) {
	role, err := h.qry.GetOrgRole(ctx, req.Msg.OrgId, req.Msg.RoleId)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.GetOrgRoleResponse{Role: toOrgRoleMsg(role)})
}

func (h *Handler) ListOrgRoles(
	ctx context.Context,
	req *connect.Request[iamv1.ListOrgRolesRequest],
) (*connect.Response[iamv1.ListOrgRolesResponse], error) {
	offset, limit, cursor := api.PaginateRequest(req.Msg.Pagination)
	rows, total, err := h.qry.ListOrgRoles(ctx, domain.ListOrgRolesInput{
		Offset: offset,
		Limit:  limit,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	msgs := make([]*iamv1.OrgRoleMessage, len(rows))
	for i, row := range rows {
		msgs[i] = toOrgRoleMsg(row)
	}
	return api.ResOK(&iamv1.ListOrgRolesResponse{
		Roles:      msgs,
		Pagination: api.PaginationResponse(int(total), offset, limit, cursor),
	})
}

// ── OrgMember RPCs ─────────────────────────────────────────────────

func (h *Handler) CreateOrgMember(
	ctx context.Context,
	req *connect.Request[iamv1.CreateOrgMemberRequest],
) (*connect.Response[iamv1.CreateOrgMemberResponse], error) {
	member, err := h.cmd.CreateOrgMember(ctx, domain.CreateOrgMemberInput{
		OrgID:         req.Msg.OrgId,
		UserID:        req.Msg.UserId,
		RoleIDs:       req.Msg.RoleIds,
		JobTitle:      req.Msg.JobTitle,
		IsMainContact: req.Msg.IsMainContact,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.CreateOrgMemberResponse{Member: toOrgMemberMsg(member)})
}

func (h *Handler) UpdateOrgMember(
	ctx context.Context,
	req *connect.Request[iamv1.UpdateOrgMemberRequest],
) (*connect.Response[iamv1.UpdateOrgMemberResponse], error) {
	member, err := h.cmd.UpdateOrgMember(ctx, domain.UpdateOrgMemberInput{
		OrgID:         req.Msg.OrgId,
		MemberID:      req.Msg.MemberId,
		RoleIDs:       req.Msg.RoleIds,
		JobTitle:      req.Msg.JobTitle,
		IsMainContact: req.Msg.IsMainContact,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.UpdateOrgMemberResponse{Member: toOrgMemberMsg(member)})
}

func (h *Handler) DeleteOrgMember(
	ctx context.Context,
	req *connect.Request[iamv1.DeleteOrgMemberRequest],
) (*connect.Response[iamv1.DeleteOrgMemberResponse], error) {
	member, err := h.cmd.DeleteOrgMember(ctx, req.Msg.OrgId, req.Msg.MemberId)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.DeleteOrgMemberResponse{Member: toOrgMemberMsg(member)})
}

func (h *Handler) GetOrgMember(
	ctx context.Context,
	req *connect.Request[iamv1.GetOrgMemberRequest],
) (*connect.Response[iamv1.GetOrgMemberResponse], error) {
	member, err := h.qry.GetOrgMember(ctx, req.Msg.OrgId, req.Msg.MemberId)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.GetOrgMemberResponse{Member: toOrgMemberMsg(member)})
}

func (h *Handler) ListOrgMembers(
	ctx context.Context,
	req *connect.Request[iamv1.ListOrgMembersRequest],
) (*connect.Response[iamv1.ListOrgMembersResponse], error) {
	offset, limit, cursor := api.PaginateRequest(req.Msg.Pagination)
	rows, total, err := h.qry.ListOrgMembers(ctx, domain.ListOrgMembersInput{
		OrgID:  req.Msg.OrgId,
		Offset: offset,
		Limit:  limit,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	msgs := make([]*iamv1.OrgMemberMessage, len(rows))
	for i, row := range rows {
		msgs[i] = toOrgMemberMsg(row)
	}
	return api.ResOK(&iamv1.ListOrgMembersResponse{
		Members:    msgs,
		Pagination: api.PaginationResponse(int(total), offset, limit, cursor),
	})
}
