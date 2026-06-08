package transport

import (
	"context"

	"connectrpc.com/connect"
	"github.com/vtuanjsorg/monorepo/libs/go/api"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
	orgapp "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/usecase"
	iamv1 "github.com/vtuanjsorg/monorepo/libs/go/buf/iam/v1"
)

// Handler implements iamv1.OrganizationServiceServer for the ConnectRPC mux.
type Handler struct {
	cmd *orgapp.Command
	qry *orgapp.Query
}

func NewHandler(cmd *orgapp.Command, qry *orgapp.Query) *Handler {
	return &Handler{cmd: cmd, qry: qry}
}

// ── helpers ────────────────────────────────────────────────────────

// orgRowToMsg converts a db row (query path) to proto message.
func orgRowToMsg(o *orgdb.Organization) *iamv1.OrganizationMessage {
	msg := &iamv1.OrganizationMessage{
		Id:        o.ID,
		Code:      o.Code,
		Name:      o.Name,
		Locked:    o.Locked,
		CreatedAt: o.CreatedAt.String(),
	}
	if o.LogoUrl != nil {
		msg.LogoUrl = *o.LogoUrl
	}
	if o.Metadata != nil && len(*o.Metadata) > 0 {
		msg.Metadata = string(*o.Metadata)
	}
	if o.Address != nil {
		msg.Address = *o.Address
	}
	if o.OwnerID != nil {
		msg.OwnerId = *o.OwnerID
	}
	if o.UpdatedAt != nil {
		msg.UpdatedAt = o.UpdatedAt.String()
	}
	return msg
}

// toOrgMsg converts a domain org (command path) to proto message.
func toOrgMsg(o *domain.Organization) *iamv1.OrganizationMessage {
	msg := &iamv1.OrganizationMessage{
		Id:        o.ID,
		Code:      o.Code,
		Name:      o.Name,
		Locked:    o.Locked,
		CreatedAt: o.CreatedAt.String(),
	}
	if o.LogoURL != nil {
		msg.LogoUrl = *o.LogoURL
	}
	if o.Metadata != nil {
		msg.Metadata = *o.Metadata
	}
	if o.Address != nil {
		msg.Address = *o.Address
	}
	if o.OwnerID != nil {
		msg.OwnerId = *o.OwnerID
	}
	if o.UpdatedAt != nil {
		msg.UpdatedAt = o.UpdatedAt.String()
	}
	return msg
}

// orgRoleRowToMsg converts a db row (query path) to proto message.
func orgRoleRowToMsg(r *orgdb.OrgRole) *iamv1.OrgRoleMessage {
	msg := &iamv1.OrgRoleMessage{
		Id:        r.ID,
		Name:      r.Name,
		IsSystem:  r.IsSystem,
		OrgId:     r.OrgID,
		CreatedAt: r.CreatedAt.String(),
	}
	if r.Description != nil {
		msg.Description = *r.Description
	}
	if r.UpdatedAt != nil {
		msg.UpdatedAt = r.UpdatedAt.String()
	}
	return msg
}

// toOrgRoleMsg converts a domain role (command path) to proto message.
func toOrgRoleMsg(r *domain.OrgRole) *iamv1.OrgRoleMessage {
	msg := &iamv1.OrgRoleMessage{
		Id:        r.ID,
		Name:      r.Name,
		IsSystem:  r.IsSystem,
		OrgId:     r.OrgID,
		CreatedAt: r.CreatedAt.String(),
	}
	if r.Description != nil {
		msg.Description = *r.Description
	}
	if r.UpdatedAt != nil {
		msg.UpdatedAt = r.UpdatedAt.String()
	}
	return msg
}

// orgMemberRowToMsg converts a db row (query path) to proto message.
func orgMemberRowToMsg(m *orgdb.OrgMember) *iamv1.OrgMemberMessage {
	msg := &iamv1.OrgMemberMessage{
		Id:        m.ID,
		OrgId:     m.OrgID,
		UserId:    m.UserID,
		RoleId:    m.RoleID,
		Disabled:  m.Disabled,
		CreatedAt: m.CreatedAt.String(),
	}
	if m.JobTitle != nil {
		msg.JobTitle = *m.JobTitle
	}
	if m.IsMainContact != nil {
		msg.IsMainContact = *m.IsMainContact
	}
	if m.UpdatedAt != nil {
		msg.UpdatedAt = m.UpdatedAt.String()
	}
	return msg
}

// toOrgMemberMsg converts a domain member (command path) to proto message.
func toOrgMemberMsg(m *domain.OrgMember) *iamv1.OrgMemberMessage {
	msg := &iamv1.OrgMemberMessage{
		Id:        m.ID,
		OrgId:     m.OrgID,
		UserId:    m.UserID,
		RoleId:    m.RoleID,
		Disabled:  m.Disabled,
		CreatedAt: m.CreatedAt.String(),
	}
	if m.JobTitle != nil {
		msg.JobTitle = *m.JobTitle
	}
	if m.IsMainContact != nil {
		msg.IsMainContact = *m.IsMainContact
	}
	if m.UpdatedAt != nil {
		msg.UpdatedAt = m.UpdatedAt.String()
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
	return api.ResOK(&iamv1.GetOrganizationResponse{Organization: orgRowToMsg(org)})
}

func (h *Handler) ListOrganizations(
	ctx context.Context,
	req *connect.Request[iamv1.ListOrganizationsRequest],
) (*connect.Response[iamv1.ListOrganizationsResponse], error) {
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
	rows, total, err := h.qry.ListOrganizations(ctx, domain.ListOrganizationsInput{
		Skip:  skip,
		Limit: limit,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	msgs := make([]*iamv1.OrganizationMessage, len(rows))
	for i, row := range rows {
		msgs[i] = orgRowToMsg(row)
	}
	return api.ResOK(&iamv1.ListOrganizationsResponse{
		Organizations: msgs,
		Pagination:    paginationResponse(int(total), skip, limit),
	})
}

// ── OrgRole RPCs ───────────────────────────────────────────────────

func (h *Handler) CreateOrgRole(
	ctx context.Context,
	req *connect.Request[iamv1.CreateOrgRoleRequest],
) (*connect.Response[iamv1.CreateOrgRoleResponse], error) {
	role, err := h.cmd.CreateOrgRole(ctx, domain.CreateOrgRoleInput{
		OrgID:       req.Msg.OrgId,
		Name:        req.Msg.Name,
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
		OrgID:       req.Msg.OrgId,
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
	return api.ResOK(&iamv1.GetOrgRoleResponse{Role: orgRoleRowToMsg(role)})
}

func (h *Handler) ListOrgRoles(
	ctx context.Context,
	req *connect.Request[iamv1.ListOrgRolesRequest],
) (*connect.Response[iamv1.ListOrgRolesResponse], error) {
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
	rows, total, err := h.qry.ListOrgRoles(ctx, domain.ListOrgRolesInput{
		OrgID: req.Msg.OrgId,
		Skip:  skip,
		Limit: limit,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	msgs := make([]*iamv1.OrgRoleMessage, len(rows))
	for i, row := range rows {
		msgs[i] = orgRoleRowToMsg(row)
	}
	return api.ResOK(&iamv1.ListOrgRolesResponse{
		Roles:      msgs,
		Pagination: paginationResponse(int(total), skip, limit),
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
		RoleID:        req.Msg.RoleId,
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
		RoleID:        req.Msg.RoleId,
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
	return api.ResOK(&iamv1.GetOrgMemberResponse{Member: orgMemberRowToMsg(member)})
}

func (h *Handler) ListOrgMembers(
	ctx context.Context,
	req *connect.Request[iamv1.ListOrgMembersRequest],
) (*connect.Response[iamv1.ListOrgMembersResponse], error) {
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
	rows, total, err := h.qry.ListOrgMembers(ctx, domain.ListOrgMembersInput{
		OrgID: req.Msg.OrgId,
		Skip:  skip,
		Limit: limit,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	msgs := make([]*iamv1.OrgMemberMessage, len(rows))
	for i, row := range rows {
		msgs[i] = orgMemberRowToMsg(row)
	}
	return api.ResOK(&iamv1.ListOrgMembersResponse{
		Members:    msgs,
		Pagination: paginationResponse(int(total), skip, limit),
	})
}
