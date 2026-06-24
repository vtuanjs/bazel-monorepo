package transport

import (
	"context"
	"net/http"
	"time"

	"connectrpc.com/connect"
	"github.com/vtuanjsorg/monorepo/libs/go/api"

	authdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/auth/domain"
	iamv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/iam/v1"
	"github.com/vtuanjsorg/monorepo/libs/gobuf/iam/v1/iamv1connect"
)

// refreshCookieName is the HttpOnly cookie carrying the refresh token. The token
// value never reaches JavaScript — only the server sets and reads it — shrinking
// the XSS blast radius. The access token still travels as a Bearer header.
const refreshCookieName = "iam_refresh_token"

// setRefreshCookie writes the rotated refresh token as an HttpOnly cookie scoped
// to the whole site. The SameSite mode is configured (REFRESH_COOKIE_SAMESITE):
// Lax for a same-domain deployment, None for cross-site (different registrable
// domains). Secure stays on always; browsers accept Secure cookies on localhost
// over http, so this also works in local dev.
func (h *Handler) setRefreshCookie(header http.Header, token string, expiresMs int64) {
	c := &http.Cookie{
		Name:     refreshCookieName,
		Value:    token,
		Path:     iamv1connect.AuthServiceGenerateTokenProcedure,
		Expires:  time.UnixMilli(expiresMs),
		HttpOnly: true,
		Secure:   true,
		SameSite: h.sameSite,
	}
	header.Add("Set-Cookie", c.String())
}

// clearRefreshCookie expires the refresh cookie (logout). Attributes must mirror
// setRefreshCookie or the browser won't match and delete it.
func (h *Handler) clearRefreshCookie(header http.Header) {
	c := &http.Cookie{
		Name:     refreshCookieName,
		Value:    "",
		Path:     iamv1connect.AuthServiceGenerateTokenProcedure,
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   true,
		SameSite: h.sameSite,
	}
	header.Add("Set-Cookie", c.String())
}

// readRefreshCookie extracts the refresh token from the request's Cookie header.
func readRefreshCookie(h http.Header) string {
	r := http.Request{Header: h}
	c, err := r.Cookie(refreshCookieName)
	if err != nil {
		return ""
	}
	return c.Value
}

type Handler struct {
	cmd authdomain.AuthCommandPort
	// sameSite is the SameSite mode applied to the refresh-token cookie.
	sameSite http.SameSite
}

func NewHandler(cmd authdomain.AuthCommandPort, sameSite http.SameSite) *Handler {
	return &Handler{cmd: cmd, sameSite: sameSite}
}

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
	res, err := api.ResOK(&iamv1.LoginByCodeResponse{
		Id:                 out.ID,
		Name:               out.Name,
		Email:              out.Email,
		Token:              out.Token,
		Expired:            out.Expired,
		Role:               out.Role,
		ChangePassRequired: out.ChangePassRequired,
		// RefreshToken is intentionally omitted from the body — it ships as an
		// HttpOnly cookie below. The expiry is non-sensitive, so the client keeps
		// it to drive its session/route guard.
		RefreshTokenExpired: out.RefreshTokenExpired,
		Orgs:                orgs,
	})
	if err != nil {
		return nil, err
	}
	h.setRefreshCookie(res.Header(), out.RefreshToken, out.RefreshTokenExpired)
	return res, nil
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
	res, err := api.ResOK(&iamv1.DirectLoginResponse{
		Id:                 out.ID,
		Name:               out.Name,
		Email:              out.Email,
		Token:              out.Token,
		Expired:            out.Expired,
		Role:               out.Role,
		ChangePassRequired: out.ChangePassRequired,
		// RefreshToken ships as an HttpOnly cookie (set below), not in the body.
		RefreshTokenExpired: out.RefreshTokenExpired,
		Orgs:                orgs,
	})
	if err != nil {
		return nil, err
	}
	h.setRefreshCookie(res.Header(), out.RefreshToken, out.RefreshTokenExpired)
	return res, nil
}

func (h *Handler) GenerateToken(
	ctx context.Context,
	req *connect.Request[iamv1.GenerateTokenRequest],
) (*connect.Response[iamv1.GenerateTokenResponse], error) {
	// The refresh token comes from the HttpOnly cookie, not the request body.
	out, err := h.cmd.GenerateToken(ctx, readRefreshCookie(req.Header()))
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	res, err := api.ResOK(&iamv1.GenerateTokenResponse{
		AccessToken:          out.AccessToken,
		AccessTokenExpiresAt: out.AccessTokenExpiresAt,
		// Rotated refresh token ships as an HttpOnly cookie (set below).
		RefreshTokenExpiresAt: out.RefreshTokenExpiresAt,
	})
	if err != nil {
		return nil, err
	}
	h.setRefreshCookie(res.Header(), out.RefreshToken, out.RefreshTokenExpiresAt)
	return res, nil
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
	res, err := api.ResOK(&iamv1.ExchangeTokenResponse{
		AccessToken:          out.AccessToken,
		AccessTokenExpiresAt: out.AccessTokenExpiresAt,
		// Rotated refresh token ships as an HttpOnly cookie (set below).
		RefreshTokenExpiresAt: out.RefreshTokenExpiresAt,
	})
	if err != nil {
		return nil, err
	}
	h.setRefreshCookie(res.Header(), out.RefreshToken, out.RefreshTokenExpiresAt)
	return res, nil
}

func (h *Handler) Authenticate(
	ctx context.Context,
	req *connect.Request[iamv1.AuthenticateRequest],
) (*connect.Response[iamv1.AuthenticateResponse], error) {
	out, err := h.cmd.Authenticate(ctx, req.Msg.GetAccessToken())
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.AuthenticateResponse{
		UserId:   out.UserID,
		Jti:      out.JTI,
		Role:     out.Role,
		OrgId:    out.OrgID,
		OrgCode:  out.OrgCode,
		OrgRoles: out.OrgRoles,
	})
}

func (h *Handler) Logout(
	ctx context.Context,
	req *connect.Request[iamv1.LogoutRequest],
) (*connect.Response[iamv1.LogoutResponse], error) {
	_ = h.cmd.Logout(ctx, readRefreshCookie(req.Header()))
	res, err := api.ResOK(&iamv1.LogoutResponse{})
	if err != nil {
		return nil, err
	}
	h.clearRefreshCookie(res.Header())
	return res, nil
}
