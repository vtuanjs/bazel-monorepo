package transport

import (
	"context"

	"connectrpc.com/connect"

	iamv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/iam/v1"
	"github.com/vtuanjsorg/monorepo/libs/gobuf/iam/v1/iamv1connect"
	sharedv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/shared/v1"
	wmsv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/wms/v1"
)

// Handler implements wmsv1connect.IamProjectionServiceHandler.
// It is a pure proxy — no database layer; all data is fetched from IAM service.
type Handler struct {
	userClient iamv1connect.UserServiceClient
	roleClient iamv1connect.RoleServiceClient
	orgClient  iamv1connect.OrganizationServiceClient
}

// NewHandler constructs an IamProjection Handler with the three IAM service clients it needs.
func NewHandler(
	userClient iamv1connect.UserServiceClient,
	roleClient iamv1connect.RoleServiceClient,
	orgClient iamv1connect.OrganizationServiceClient,
) *Handler {
	return &Handler{
		userClient: userClient,
		roleClient: roleClient,
		orgClient:  orgClient,
	}
}

// ListUserProjections proxies to IAM UserService.ListUsers and maps the result.
func (h *Handler) ListUserProjections(
	ctx context.Context,
	req *connect.Request[wmsv1.ListUserProjectionsRequest],
) (*connect.Response[wmsv1.ListUserProjectionsResponse], error) {
	input := req.Msg.GetInput()
	iamReq := connect.NewRequest(&iamv1.ListUsersRequest{
		Pagination: inputToPagination(input),
	})
	iamReq.Header().Set("Authorization", req.Header().Get("Authorization"))

	resp, err := h.userClient.ListUsers(ctx, iamReq)
	if err != nil {
		return nil, err
	}

	users := make([]*wmsv1.UserProjection, 0, len(resp.Msg.GetUsers()))
	for _, u := range resp.Msg.GetUsers() {
		users = append(users, userToProjection(u))
	}

	total := int32(0)
	if p := resp.Msg.GetPagination(); p != nil {
		total = p.GetTotal()
	}

	return connect.NewResponse(&wmsv1.ListUserProjectionsResponse{
		Users: users,
		Total: total,
	}), nil
}

// ListRoleProjections proxies to IAM RoleService.ListRoles and maps the result.
func (h *Handler) ListRoleProjections(
	ctx context.Context,
	req *connect.Request[wmsv1.ListRoleProjectionsRequest],
) (*connect.Response[wmsv1.ListRoleProjectionsResponse], error) {
	iamReq := connect.NewRequest(&iamv1.ListRolesRequest{})
	iamReq.Header().Set("Authorization", req.Header().Get("Authorization"))

	resp, err := h.roleClient.ListRoles(ctx, iamReq)
	if err != nil {
		return nil, err
	}

	roles := make([]*wmsv1.RoleProjection, 0, len(resp.Msg.GetRoles()))
	for _, r := range resp.Msg.GetRoles() {
		roles = append(roles, roleToProjection(r))
	}

	return connect.NewResponse(&wmsv1.ListRoleProjectionsResponse{
		Roles: roles,
		Total: int32(len(roles)),
	}), nil
}

// ListCompanyProjections proxies to IAM OrganizationService.ListOrganizations and maps the result.
func (h *Handler) ListCompanyProjections(
	ctx context.Context,
	req *connect.Request[wmsv1.ListCompanyProjectionsRequest],
) (*connect.Response[wmsv1.ListCompanyProjectionsResponse], error) {
	input := req.Msg.GetInput()
	iamReq := connect.NewRequest(&iamv1.ListOrganizationsRequest{
		Pagination: inputToPagination(input),
	})
	iamReq.Header().Set("Authorization", req.Header().Get("Authorization"))

	resp, err := h.orgClient.ListOrganizations(ctx, iamReq)
	if err != nil {
		return nil, err
	}

	companies := make([]*wmsv1.CompanyProjection, 0, len(resp.Msg.GetOrganizations()))
	for _, o := range resp.Msg.GetOrganizations() {
		companies = append(companies, orgToProjection(o))
	}

	total := int32(0)
	if p := resp.Msg.GetPagination(); p != nil {
		total = p.GetTotal()
	}

	return connect.NewResponse(&wmsv1.ListCompanyProjectionsResponse{
		Companies: companies,
		Total:     total,
	}), nil
}

// inputToPagination converts a WMS ListInput into an IAM PaginationRequest.
// input may be nil; returns nil in that case (IAM will use its own defaults).
func inputToPagination(input *wmsv1.ListInput) *sharedv1.PaginationRequest {
	if input == nil {
		return nil
	}
	return &sharedv1.PaginationRequest{
		Page:  input.GetPage(),
		Limit: input.GetLimit(),
	}
}

// userToProjection maps an IAM UserMessage to a WMS UserProjection.
func userToProjection(u *iamv1.UserMessage) *wmsv1.UserProjection {
	return &wmsv1.UserProjection{
		Id:    u.GetId(),
		Name:  u.GetName(),
		Email: u.GetEmail(),
		Role:  u.GetRole(),
	}
}

// roleToProjection maps an IAM SystemRoleMessage to a WMS RoleProjection.
// IAM roles have no separate display_name; Description is used as display_name.
func roleToProjection(r *iamv1.SystemRoleMessage) *wmsv1.RoleProjection {
	return &wmsv1.RoleProjection{
		Id:          r.GetId(),
		Name:        r.GetName(),
		DisplayName: r.GetDescription(),
	}
}

// orgToProjection maps an IAM OrganizationMessage to a WMS CompanyProjection.
func orgToProjection(o *iamv1.OrganizationMessage) *wmsv1.CompanyProjection {
	return &wmsv1.CompanyProjection{
		Id:   o.GetId(),
		Name: o.GetName(),
		Code: o.GetCode(),
	}
}
