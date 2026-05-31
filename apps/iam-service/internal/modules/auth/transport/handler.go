package transport

import (
	"context"

	"connectrpc.com/connect"
	"github.com/vtuanjsorg/monorepo/libs/go/api"

	iamv1 "github.com/vtuanjsorg/monorepo/libs/go/buf/iam/v1"
	"github.com/vtuanjsorg/monorepo/libs/go/buf/iam/v1/iamv1connect"
	authapp "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/auth/usecase"
	cserver "github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

type Handler struct {
	cmd *authapp.Command
}

var _ iamv1connect.AuthServiceHandler = (*Handler)(nil)

func NewHandler(cmd *authapp.Command) *Handler { return &Handler{cmd: cmd} }

func (h *Handler) Login(
	ctx context.Context,
	req *connect.Request[iamv1.LoginRequest],
) (*connect.Response[iamv1.LoginResponse], error) {
	out, err := h.cmd.Login(ctx, authapp.LoginInput{
		Email:    req.Msg.Email,
		Password: req.Msg.Password,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.LoginResponse{
		Tokens: &iamv1.TokenPair{
			AccessToken:  out.AccessToken,
			RefreshToken: out.RefreshToken,
			TokenType:    out.TokenType,
		},
	})
}

func (h *Handler) Refresh(
	ctx context.Context,
	req *connect.Request[iamv1.RefreshRequest],
) (*connect.Response[iamv1.RefreshResponse], error) {
	out, err := h.cmd.Refresh(ctx, authapp.RefreshInput{RefreshToken: req.Msg.RefreshToken})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.RefreshResponse{
		Tokens: &iamv1.TokenPair{
			AccessToken:  out.AccessToken,
			RefreshToken: out.RefreshToken,
			TokenType:    out.TokenType,
		},
	})
}

func (h *Handler) Logout(
	ctx context.Context,
	req *connect.Request[iamv1.LogoutRequest],
) (*connect.Response[iamv1.LogoutResponse], error) {
	jti := cserver.JTIFromCtx(ctx)
	_ = h.cmd.Logout(ctx, authapp.LogoutInput{
		AccessJTI:    jti,
		RefreshToken: req.Msg.RefreshToken,
	})
	return api.ResOK(&iamv1.LogoutResponse{})
}
