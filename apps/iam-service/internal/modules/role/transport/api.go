package transport

import (
	"context"

	"connectrpc.com/connect"
	"github.com/vtuanjsorg/monorepo/libs/go/api"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain"
	roleapp "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/usecase"
	iamv1 "github.com/vtuanjsorg/monorepo/libs/go/buf/iam/v1"
	"github.com/vtuanjsorg/monorepo/libs/go/buf/iam/v1/iamv1connect"
)

type Handler struct {
	cmd *roleapp.Command
	qry *roleapp.Query
}

var _ iamv1connect.RoleServiceHandler = (*Handler)(nil)

func NewHandler(cmd *roleapp.Command, qry *roleapp.Query) *Handler {
	return &Handler{cmd: cmd, qry: qry}
}

func (h *Handler) CreateRole(
	ctx context.Context,
	req *connect.Request[iamv1.CreateRoleRequest],
) (*connect.Response[iamv1.CreateRoleResponse], error) {
	out, err := h.cmd.Create(ctx, domain.CreateInput{
		Name:        req.Msg.Name,
		Description: req.Msg.Description,
		Permissions: req.Msg.Permissions,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.CreateRoleResponse{Role: toRoleMsg(out)})
}

func (h *Handler) ListRoles(
	ctx context.Context,
	_ *connect.Request[iamv1.ListRolesRequest],
) (*connect.Response[iamv1.ListRolesResponse], error) {
	roles, err := h.qry.List(ctx)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	msgs := make([]*iamv1.SystemRoleMessage, len(roles))
	for i, r := range roles {
		msgs[i] = toRoleMsg(r)
	}
	return api.ResOK(&iamv1.ListRolesResponse{Roles: msgs})
}

func (h *Handler) GetRole(
	ctx context.Context,
	req *connect.Request[iamv1.GetRoleRequest],
) (*connect.Response[iamv1.GetRoleResponse], error) {
	out, err := h.qry.GetByID(ctx, req.Msg.Id)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.GetRoleResponse{Role: toRoleMsg(out)})
}

func (h *Handler) DeleteRole(
	ctx context.Context,
	req *connect.Request[iamv1.DeleteRoleRequest],
) (*connect.Response[iamv1.DeleteRoleResponse], error) {
	if err := h.cmd.Delete(ctx, req.Msg.Id); err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.DeleteRoleResponse{})
}

func toRoleMsg(r *domain.RoleOutput) *iamv1.SystemRoleMessage {
	perms := make([]*iamv1.SystemPermissionMessage, len(r.Permissions))
	for i, p := range r.Permissions {
		perms[i] = &iamv1.SystemPermissionMessage{Id: uint32(p.ID), Action: p.Action}
	}
	return &iamv1.SystemRoleMessage{
		Id:          r.ID,
		Name:        r.Name,
		Description: r.Description,
		Permissions: perms,
		CreatedAt:   r.CreatedAt.String(),
	}
}
