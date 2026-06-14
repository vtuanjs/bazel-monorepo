package transport

import (
	"context"

	"connectrpc.com/connect"
	"github.com/vtuanjsorg/monorepo/libs/go/api"

	authdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/auth/domain"
	iamv1 "github.com/vtuanjsorg/monorepo/libs/go/buf/iam/v1"
)

type Handler struct {
	cmd authdomain.AuthCommandPort
}

func NewHandler(cmd authdomain.AuthCommandPort) *Handler { return &Handler{cmd: cmd} }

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
	orgs := make([]*iamv1.OrgInfo, 0, len(out.Orgs))
	for _, o := range out.Orgs {
		orgs = append(orgs, &iamv1.OrgInfo{
			Id:      o.ID,
			Name:    o.Name,
			Code:    o.Code,
			LogoUrl: o.LogoURL,
		})
	}
	return api.ResOK(&iamv1.LoginByCodeResponse{
		Id:                  out.ID,
		Name:                out.Name,
		Email:               out.Email,
		Token:               out.Token,
		Expired:             out.Expired,
		Role:                out.Role,
		ChangePassRequired:  out.ChangePassRequired,
		RefreshToken:        out.RefreshToken,
		RefreshTokenExpired: out.RefreshTokenExpired,
		Orgs:                orgs,
	})
}

func (h *Handler) DirectLogin(
	ctx context.Context,
	req *connect.Request[iamv1.DirectLoginRequest],
) (*connect.Response[iamv1.DirectLoginResponse], error) {
	out, err := h.cmd.DirectLogin(ctx, authdomain.LoginInput{
		Username: req.Msg.GetUsername(),
		Password: req.Msg.GetPassword(),
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	orgs := make([]*iamv1.OrgInfo, 0, len(out.Orgs))
	for _, o := range out.Orgs {
		orgs = append(orgs, &iamv1.OrgInfo{
			Id:      o.ID,
			Name:    o.Name,
			Code:    o.Code,
			LogoUrl: o.LogoURL,
		})
	}
	return api.ResOK(&iamv1.DirectLoginResponse{
		Id:                  out.ID,
		Name:                out.Name,
		Email:               out.Email,
		Token:               out.Token,
		Expired:             out.Expired,
		Role:                out.Role,
		ChangePassRequired:  out.ChangePassRequired,
		RefreshToken:        out.RefreshToken,
		RefreshTokenExpired: out.RefreshTokenExpired,
		Orgs:                orgs,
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
		AccessToken:           out.AccessToken,
		AccessTokenExpiresAt:  out.AccessTokenExpiresAt,
		RefreshToken:          out.RefreshToken,
		RefreshTokenExpiresAt: out.RefreshTokenExpiresAt,
	})
}

func (h *Handler) ExchangeToken(
	ctx context.Context,
	req *connect.Request[iamv1.ExchangeTokenRequest],
) (*connect.Response[iamv1.ExchangeTokenResponse], error) {
	out, err := h.cmd.ExchangeToken(ctx, authdomain.ExchangeTokenInput{
		AccessToken: req.Msg.GetAccessToken(),
		OrgCode:     req.Msg.GetOrgCode(),
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.ExchangeTokenResponse{
		AccessToken:           out.AccessToken,
		AccessTokenExpiresAt:  out.AccessTokenExpiresAt,
		RefreshToken:          out.RefreshToken,
		RefreshTokenExpiresAt: out.RefreshTokenExpiresAt,
	})
}

func (h *Handler) Logout(
	ctx context.Context,
	req *connect.Request[iamv1.LogoutRequest],
) (*connect.Response[iamv1.LogoutResponse], error) {
	_ = h.cmd.Logout(ctx, req.Msg.GetRefreshToken())
	return api.ResOK(&iamv1.LogoutResponse{})
}
