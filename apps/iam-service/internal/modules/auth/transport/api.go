package transport

import (
	"context"

	"connectrpc.com/connect"
	"github.com/vtuanjsorg/monorepo/libs/go/api"

	authdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/auth/domain"
	authapp "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/auth/usecase"
	iamv1 "github.com/vtuanjsorg/monorepo/libs/go/buf/iam/v1"
)

type Handler struct {
	cmd *authapp.Command
}

func NewHandler(cmd *authapp.Command) *Handler { return &Handler{cmd: cmd} }

func (h *Handler) Login(
	ctx context.Context,
	req *connect.Request[iamv1.LoginRequest],
) (*connect.Response[iamv1.LoginResponse], error) {
	out, err := h.cmd.Login(ctx, authdomain.LoginInput{
		Username: req.Msg.GetUsername(),
		Password: req.Msg.GetPassword(),
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.LoginResponse{
		Id:                 out.ID,
		Name:               out.Name,
		Email:              out.Email,
		Token:              out.Token,
		Expired:            out.Expired,
		IsInternal:         out.IsInternal,
		ChangePassRequired: out.ChangePassRequired,
	})
}

func (h *Handler) LoginCode(
	ctx context.Context,
	req *connect.Request[iamv1.LoginCodeRequest],
) (*connect.Response[iamv1.LoginCodeResponse], error) {
	out, err := h.cmd.LoginCode(ctx, authdomain.LoginInput{
		Username: req.Msg.GetUsername(),
		Password: req.Msg.GetPassword(),
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.LoginCodeResponse{
		Code:    out.Code,
		Expired: out.Expired,
	})
}

func (h *Handler) LoginByCode(
	ctx context.Context,
	req *connect.Request[iamv1.LoginByCodeRequest],
) (*connect.Response[iamv1.LoginByCodeResponse], error) {
	out, err := h.cmd.LoginByCode(ctx, req.Msg.GetCode())
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.LoginByCodeResponse{
		Id:                 out.ID,
		Name:               out.Name,
		Email:              out.Email,
		Token:              out.Token,
		Expired:            out.Expired,
		IsInternal:         out.IsInternal,
		ChangePassRequired: out.ChangePassRequired,
	})
}

func (h *Handler) RefreshLogin(
	ctx context.Context,
	req *connect.Request[iamv1.RefreshLoginRequest],
) (*connect.Response[iamv1.RefreshLoginResponse], error) {
	out, err := h.cmd.RefreshLogin(ctx, authdomain.LoginInput{
		Username: req.Msg.GetUsername(),
		Password: req.Msg.GetPassword(),
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.RefreshLoginResponse{
		Id:                   out.ID,
		Name:                 out.Name,
		Email:                out.Email,
		Token:                out.Token,
		Expired:              out.Expired,
		IsInternal:           out.IsInternal,
		ChangePassRequired:   out.ChangePassRequired,
		RefreshToken:         out.RefreshToken,
		RefreshTokenExpired:  out.RefreshTokenExpired,
	})
}

func (h *Handler) GenerateToken(
	ctx context.Context,
	req *connect.Request[iamv1.GenerateTokenRequest],
) (*connect.Response[iamv1.GenerateTokenResponse], error) {
	out, err := h.cmd.GenerateToken(ctx, req.Msg.GetRefreshToken())
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.GenerateTokenResponse{
		AccessToken:            out.AccessToken,
		AccessTokenExpiresAt:   out.AccessTokenExpiresAt,
		RefreshToken:           out.RefreshToken,
		RefreshTokenExpiresAt:  out.RefreshTokenExpiresAt,
	})
}

func (h *Handler) Logout(
	ctx context.Context,
	req *connect.Request[iamv1.LogoutRequest],
) (*connect.Response[iamv1.LogoutResponse], error) {
	_ = h.cmd.Logout(ctx, req.Msg.GetRefreshToken())
	return api.ResOK(&iamv1.LogoutResponse{})
}
