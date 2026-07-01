package transport

import (
	"context"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/vtuanjsorg/monorepo/libs/go/api"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/database"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	userdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/repository/db"
	iamv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/iam/v1"
)

type Handler struct {
	cmd domain.UserCommandPort
	qry domain.UserQueryPort
	q   userdb.Querier
	db  database.DB
}

// var _ iamv1connect.UserServiceHandler = (*Handler)(nil) // restored once connect file updated

func NewHandler(cmd domain.UserCommandPort, qry domain.UserQueryPort, q userdb.Querier, db database.DB) *Handler {
	return &Handler{cmd: cmd, qry: qry, q: q, db: db}
}

func toUserMsg(u *domain.UserOutput) *iamv1.UserMessage {
	msg := &iamv1.UserMessage{
		Id:                 u.ID,
		Role:               u.Role.String(),
		Email:              u.Email,
		Salutation:         u.Salutation,
		FirstName:          u.FirstName,
		LastName:           u.LastName,
		Name:               u.Name,
		AvatarUrl:          u.AvatarURL,
		ChangePassRequired: u.ChangePassRequired,
		Locked:             u.Locked,
		Activated:          u.Activated,
		RefId:              u.RefID,
		RefDescription:     u.RefDescription,
		CreatedAt:          timestamppb.New(u.CreatedAt),
		UpdatedAt:          api.NulableTimeToProto(u.UpdatedAt),
	}
	if u.LastLogin != nil {
		msg.LastLogin = u.LastLogin.String()
	}
	return msg
}

func toCurrentUserInfo(u *domain.UserOutput) *iamv1.CurrentUserInfo {
	return &iamv1.CurrentUserInfo{
		Id:                 u.ID,
		Email:              u.Email,
		Salutation:         u.Salutation,
		FirstName:          u.FirstName,
		LastName:           u.LastName,
		Name:               u.Name,
		AvatarUrl:          u.AvatarURL,
		ChangePassRequired: u.ChangePassRequired,
	}
}

// ── Public RPCs ────────────────────────────────────────────────────

func (h *Handler) RegisterUser(
	ctx context.Context,
	req *connect.Request[iamv1.RegisterUserRequest],
) (*connect.Response[iamv1.RegisterUserResponse], error) {
	out, err := h.cmd.RegisterUser(ctx, domain.CreateInput{
		Email:      req.Msg.GetEmail(),
		Password:   req.Msg.GetPassword(),
		Name:       req.Msg.GetName(),
		Salutation: req.Msg.GetSalutation(),
		FirstName:  req.Msg.GetFirstName(),
		LastName:   req.Msg.GetLastName(),
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.RegisterUserResponse{User: toUserMsg(out)})
}

func (h *Handler) VerifyEmail(
	ctx context.Context,
	req *connect.Request[iamv1.VerifyEmailRequest],
) (*connect.Response[iamv1.VerifyEmailResponse], error) {
	out, err := h.cmd.VerifyEmail(ctx, req.Msg.GetCode())
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.VerifyEmailResponse{User: toUserMsg(out)})
}

func (h *Handler) ResendVerification(
	ctx context.Context,
	req *connect.Request[iamv1.ResendVerificationRequest],
) (*connect.Response[iamv1.ResendVerificationResponse], error) {
	_ = h.cmd.ResendVerification(ctx, req.Msg.GetUsername())
	return api.ResOK(&iamv1.ResendVerificationResponse{Message: "verification email sent"})
}

func (h *Handler) ForgotPassword(
	ctx context.Context,
	req *connect.Request[iamv1.ForgotPasswordRequest],
) (*connect.Response[iamv1.ForgotPasswordResponse], error) {
	out, err := h.cmd.ForgotPassword(ctx, req.Msg.GetUsername())
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.ForgotPasswordResponse{User: toUserMsg(out)})
}

func (h *Handler) ResetPassword(
	ctx context.Context,
	req *connect.Request[iamv1.ResetPasswordRequest],
) (*connect.Response[iamv1.ResetPasswordResponse], error) {
	out, err := h.cmd.ResetPassword(ctx, req.Msg.GetCode(), req.Msg.GetNewPassword())
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.ResetPasswordResponse{User: toUserMsg(out)})
}

// ── JWT required ───────────────────────────────────────────────────

func (h *Handler) GetCurrentUser(
	ctx context.Context,
	req *connect.Request[iamv1.GetCurrentUserRequest],
) (*connect.Response[iamv1.GetCurrentUserResponse], error) {
	out, err := h.qry.GetCurrentUser(ctx)
	if err != nil {
		return nil, api.NewRPCError(err)
	}

	resp := &iamv1.GetCurrentUserResponse{User: toCurrentUserInfo(out)}

	if orgID := req.Msg.GetOrgId(); orgID != "" {
		row, err := h.q.GetOrgByID(ctx, h.db, userdb.GetOrgByIDParams{ID: orgID})
		if err != nil {
			return nil, api.NewRPCError(err)
		}
		if row != nil {
			org := &iamv1.OrgInfo{
				Id:   row.ID,
				Name: row.Name,
				Code: row.Code,
			}
			if row.LogoUrl != nil {
				org.LogoUrl = *row.LogoUrl
			}
			resp.Org = org
		}

		userID := cserver.UserIDFromCtx(ctx)
		roleRows, err := h.q.ListOrgRolesByUserAndOrg(ctx, h.db, userdb.ListOrgRolesByUserAndOrgParams{
			UserID: userID,
			OrgID:  orgID,
		})
		if err != nil {
			return nil, api.NewRPCError(err)
		}
		roles := make([]*iamv1.OrgRoleInfo, len(roleRows))
		for i, r := range roleRows {
			roles[i] = &iamv1.OrgRoleInfo{
				Id:   r.ID,
				Name: r.Name,
			}
		}
		resp.OrgRoles = roles
	}

	return api.ResOK(resp)
}

func (h *Handler) ChangePassword(
	ctx context.Context,
	req *connect.Request[iamv1.ChangePasswordRequest],
) (*connect.Response[iamv1.ChangePasswordResponse], error) {
	out, err := h.cmd.ChangePassword(ctx, req.Msg.GetOldPassword(), req.Msg.GetNewPassword())
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.ChangePasswordResponse{User: toUserMsg(out)})
}

// ── JWT + role ─────────────────────────────────────────────────────

func (h *Handler) ListUsers(
	ctx context.Context,
	req *connect.Request[iamv1.ListUsersRequest],
) (*connect.Response[iamv1.ListUsersResponse], error) {
	offset, limit, cursor := api.PaginateRequest(req.Msg.GetPagination())

	in := domain.ListInput{Offset: offset, Limit: limit}
	if f := req.Msg.GetFilter(); f != nil {
		in.Activated = api.BoolValueToPtr(f.GetActivated())
		in.Locked = api.BoolValueToPtr(f.GetLocked())
		in.Role = api.StringValueToPtr(f.GetRole())
		if search := f.GetSearch(); search != "" {
			in.Search = &search
		}
	}

	users, total, err := h.qry.List(ctx, in)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	msgs := make([]*iamv1.UserMessage, len(users))
	for i, u := range users {
		msgs[i] = toUserMsg(&u)
	}
	return api.ResOK(&iamv1.ListUsersResponse{
		Users:      msgs,
		Pagination: api.PaginationResponse(int(total), offset, limit, cursor),
	})
}

func (h *Handler) GetUser(
	ctx context.Context,
	req *connect.Request[iamv1.GetUserRequest],
) (*connect.Response[iamv1.GetUserResponse], error) {
	out, err := h.qry.GetByID(ctx, req.Msg.GetId())
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.GetUserResponse{User: toUserMsg(out)})
}

func (h *Handler) ActivateUser(
	ctx context.Context,
	req *connect.Request[iamv1.ActivateUserRequest],
) (*connect.Response[iamv1.ActivateUserResponse], error) {
	out, err := h.cmd.ActivateUser(ctx, req.Msg.GetId())
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.ActivateUserResponse{User: toUserMsg(out)})
}

func (h *Handler) BlockUser(
	ctx context.Context,
	req *connect.Request[iamv1.BlockUserRequest],
) (*connect.Response[iamv1.BlockUserResponse], error) {
	out, err := h.cmd.BlockUser(ctx, req.Msg.GetId())
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.BlockUserResponse{User: toUserMsg(out)})
}

func (h *Handler) UnlockUser(
	ctx context.Context,
	req *connect.Request[iamv1.UnlockUserRequest],
) (*connect.Response[iamv1.UnlockUserResponse], error) {
	out, err := h.cmd.UnlockUser(ctx, req.Msg.GetId())
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.UnlockUserResponse{User: toUserMsg(out)})
}
