package transport

import (
	"context"

	"connectrpc.com/connect"
	"github.com/vtuanjsorg/monorepo/libs/go/api"
	"github.com/vtuanjsorg/monorepo/libs/go/buf/iam/v1/iamv1connect"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	userapp "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/usecase"
	iamv1 "github.com/vtuanjsorg/monorepo/libs/go/buf/iam/v1"
)

type Handler struct {
	cmd *userapp.Command
	qry *userapp.Query
}

var _ iamv1connect.UserServiceHandler = (*Handler)(nil)

func NewHandler(cmd *userapp.Command, qry *userapp.Query) *Handler {
	return &Handler{cmd: cmd, qry: qry}
}

func (h *Handler) CreateUser(
	ctx context.Context,
	req *connect.Request[iamv1.CreateUserRequest],
) (*connect.Response[iamv1.CreateUserResponse], error) {
	out, err := h.cmd.Create(ctx, domain.CreateInput{
		Email:     req.Msg.Email,
		Password:  req.Msg.Password,
		FirstName: req.Msg.FirstName,
		LastName:  req.Msg.LastName,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.CreateUserResponse{User: toUserMsg(out)})
}

func (h *Handler) ListUsers(
	ctx context.Context,
	req *connect.Request[iamv1.ListUsersRequest],
) (*connect.Response[iamv1.ListUsersResponse], error) {
	users, total, err := h.qry.List(ctx, domain.ListInput{
		Page:  int(req.Msg.Page),
		Limit: int(req.Msg.Limit),
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	msgs := make([]*iamv1.UserMessage, len(users))
	for i, u := range users {
		msgs[i] = toUserMsg(u)
	}
	return api.ResOK(&iamv1.ListUsersResponse{
		Users: msgs,
		Total: total,
		Page:  req.Msg.Page,
		Limit: req.Msg.Limit,
	})
}

func (h *Handler) GetUser(
	ctx context.Context,
	req *connect.Request[iamv1.GetUserRequest],
) (*connect.Response[iamv1.GetUserResponse], error) {
	out, err := h.qry.GetByID(ctx, req.Msg.Id)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.GetUserResponse{User: toUserMsg(out)})
}

func (h *Handler) UpdateUser(
	ctx context.Context,
	req *connect.Request[iamv1.UpdateUserRequest],
) (*connect.Response[iamv1.UpdateUserResponse], error) {
	out, err := h.cmd.Update(ctx, req.Msg.Id, domain.UpdateInput{
		FirstName: req.Msg.FirstName,
		LastName:  req.Msg.LastName,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.UpdateUserResponse{User: toUserMsg(out)})
}

func (h *Handler) DeleteUser(
	ctx context.Context,
	req *connect.Request[iamv1.DeleteUserRequest],
) (*connect.Response[iamv1.DeleteUserResponse], error) {
	if err := h.cmd.Delete(ctx, req.Msg.Id); err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.DeleteUserResponse{})
}

func (h *Handler) AssignRole(
	ctx context.Context,
	req *connect.Request[iamv1.AssignRoleRequest],
) (*connect.Response[iamv1.AssignRoleResponse], error) {
	out, err := h.cmd.AssignRole(ctx, domain.AssignRoleInput{
		UserID: req.Msg.UserId,
		RoleID: req.Msg.RoleId,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.AssignRoleResponse{User: toUserMsg(out)})
}

func toUserMsg(u *domain.UserOutput) *iamv1.UserMessage {
	roles := make([]*iamv1.RoleSummary, len(u.Roles))
	for i, r := range u.Roles {
		roles[i] = &iamv1.RoleSummary{Id: r.ID, Name: r.Name}
	}
	return &iamv1.UserMessage{
		Id:        u.ID,
		Email:     u.Email,
		FirstName: u.FirstName,
		LastName:  u.LastName,
		FullName:  u.FullName,
		Status:    u.Status,
		Roles:     roles,
		CreatedAt: u.CreatedAt.String(),
		UpdatedAt: u.UpdatedAt.String(),
	}
}
