package transport

import (
	"context"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/vtuanjsorg/monorepo/libs/go/api"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/val"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	iamv1 "github.com/vtuanjsorg/monorepo/libs/go/buf/iam/v1"
)

type Handler struct {
	cmd domain.UserCommandPort
	qry domain.UserQueryPort
}

// var _ iamv1connect.UserServiceHandler = (*Handler)(nil) // restored once connect file updated

func NewHandler(cmd domain.UserCommandPort, qry domain.UserQueryPort) *Handler {
	return &Handler{cmd: cmd, qry: qry}
}

func toUserMsg(u *domain.UserOutput) *iamv1.UserMessage {
	msg := &iamv1.UserMessage{
		Id:                 u.ID,
		Role:               val.DerefStr(u.Role, ""),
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
		UpdatedAt:          val.TimeProto(u.UpdatedAt),
	}
	if u.LastLogin != nil {
		msg.LastLogin = u.LastLogin.String()
	}
	return msg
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
	userID := cserver.UserIDFromCtx(ctx)
	out, err := h.qry.GetCurrentUser(ctx, userID)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.GetCurrentUserResponse{User: toUserMsg(out)})
}

func (h *Handler) ChangePassword(
	ctx context.Context,
	req *connect.Request[iamv1.ChangePasswordRequest],
) (*connect.Response[iamv1.ChangePasswordResponse], error) {
	userID := cserver.UserIDFromCtx(ctx)
	out, err := h.cmd.ChangePassword(ctx, userID, req.Msg.GetOldPassword(), req.Msg.GetNewPassword())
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
	skip, limit, offset := api.PaginateRequest(req.Msg.GetPagination())

	in := domain.ListInput{Skip: skip, Limit: limit}
	if f := req.Msg.GetFilter(); f != nil {
		activated := f.GetActivated()
		locked := f.GetLocked()
		if role := f.GetRole(); role != "" {
			in.Role = &role
		}
		in.Activated = &activated
		in.Locked = &locked
	}

	users, total, err := h.qry.List(ctx, in)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	msgs := make([]*iamv1.UserMessage, len(users))
	for i, u := range users {
		msgs[i] = toUserMsg(u)
	}
	return api.ResOK(&iamv1.ListUsersResponse{
		Users:      msgs,
		Pagination: api.PaginationResponse(int(total), skip, limit, offset),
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
