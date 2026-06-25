package transport

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	authdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/auth/domain"
	mock_auth_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/auth/domain/mock"
	iamv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/iam/v1"
)

func TestAuthHandler_Login(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_auth_domain.MockAuthCommandPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_auth_domain.NewMockAuthCommandPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, sameSite: http.SameSiteLaxMode}, mockCmd: cmd}
	}

	t.Run("return error when command fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockCmd.EXPECT().Login(ctx, authdomain.LoginInput{Username: "user@example.com", Password: "pass"}).
			Return(nil, errors.New("invalid credentials"))
		// act
		resp, err := s.sut.Login(ctx, connect.NewRequest(&iamv1.LoginRequest{Username: "user@example.com", Password: "pass"}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return response on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		out := &authdomain.LoginOutput{Code: "abc123", Expired: 9999}
		s.mockCmd.EXPECT().Login(ctx, authdomain.LoginInput{Username: "user@example.com", Password: "pass"}).
			Return(out, nil)
		// act
		resp, err := s.sut.Login(ctx, connect.NewRequest(&iamv1.LoginRequest{Username: "user@example.com", Password: "pass"}))
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "abc123", resp.Msg.Code)
		assert.Equal(t, int64(9999), resp.Msg.Expired)
	})
}

func TestAuthHandler_LoginByCode(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_auth_domain.MockAuthCommandPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_auth_domain.NewMockAuthCommandPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, sameSite: http.SameSiteLaxMode}, mockCmd: cmd}
	}

	t.Run("return error when command fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockCmd.EXPECT().LoginByCode(ctx, "login-code-1").Return(nil, errors.New("code expired"))
		// act
		resp, err := s.sut.LoginByCode(ctx, connect.NewRequest(&iamv1.LoginByCodeRequest{Code: "login-code-1"}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return response on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		out := &authdomain.LoginByCodeOutput{
			ID:    "user-1",
			Email: "user@example.com",
			Token: "access-token",
			Orgs:  []authdomain.OrgSummary{{ID: "org-1", Name: "Acme", Code: "ACM"}},
		}
		s.mockCmd.EXPECT().LoginByCode(ctx, "login-code-1").Return(out, nil)
		// act
		resp, err := s.sut.LoginByCode(ctx, connect.NewRequest(&iamv1.LoginByCodeRequest{Code: "login-code-1"}))
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "user-1", resp.Msg.Id)
		assert.Equal(t, "access-token", resp.Msg.Token)
		assert.Len(t, resp.Msg.Orgs, 1)
		assert.Equal(t, "org-1", resp.Msg.Orgs[0].Id)
	})
}

func TestAuthHandler_DirectLogin(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_auth_domain.MockAuthCommandPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_auth_domain.NewMockAuthCommandPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, sameSite: http.SameSiteLaxMode}, mockCmd: cmd}
	}

	t.Run("return error when command fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockCmd.EXPECT().DirectLogin(ctx, authdomain.LoginInput{Username: "user@example.com", Password: "pass"}).
			Return(nil, errors.New("invalid credentials"))
		// act
		resp, err := s.sut.DirectLogin(ctx, connect.NewRequest(&iamv1.DirectLoginRequest{Username: "user@example.com", Password: "pass"}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return response on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		out := &authdomain.DirectLoginOutput{ID: "user-1", Email: "user@example.com", Token: "access-token", RefreshToken: "refresh-token"}
		s.mockCmd.EXPECT().DirectLogin(ctx, authdomain.LoginInput{Username: "user@example.com", Password: "pass"}).
			Return(out, nil)
		// act
		resp, err := s.sut.DirectLogin(ctx, connect.NewRequest(&iamv1.DirectLoginRequest{Username: "user@example.com", Password: "pass"}))
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "user-1", resp.Msg.Id)
		assert.Equal(t, "access-token", resp.Msg.Token)
		// Refresh token ships as an HttpOnly cookie, never in the body.
		assert.Empty(t, resp.Msg.RefreshToken)
		setCookie := resp.Header().Get("Set-Cookie")
		assert.Contains(t, setCookie, "iam_refresh_token=refresh-token")
		assert.Contains(t, setCookie, "HttpOnly")
		// SameSite mode is taken from the configured handler value.
		assert.Contains(t, setCookie, "SameSite=Lax")
	})

	t.Run("use app-specific cookie name from X-App-Name header", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		out := &authdomain.DirectLoginOutput{ID: "user-1", Email: "user@example.com", Token: "access-token", RefreshToken: "refresh-token"}
		s.mockCmd.EXPECT().DirectLogin(ctx, authdomain.LoginInput{Username: "user@example.com", Password: "pass"}).
			Return(out, nil)
		// act
		req := connect.NewRequest(&iamv1.DirectLoginRequest{Username: "user@example.com", Password: "pass"})
		req.Header().Set("X-App-Name", "wms")
		resp, err := s.sut.DirectLogin(ctx, req)
		// assert
		assert.NoError(t, err)
		setCookie := resp.Header().Get("Set-Cookie")
		assert.Contains(t, setCookie, "wms_refresh_token=refresh-token")
		assert.NotContains(t, setCookie, "iam_refresh_token")
	})
}

func TestAuthHandler_GenerateToken(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_auth_domain.MockAuthCommandPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_auth_domain.NewMockAuthCommandPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, sameSite: http.SameSiteLaxMode}, mockCmd: cmd}
	}

	t.Run("return error when command fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockCmd.EXPECT().GenerateToken(ctx, "refresh-token").Return(nil, errors.New("token expired"))
		// act
		req := connect.NewRequest(&iamv1.GenerateTokenRequest{})
		req.Header().Set("Cookie", "iam_refresh_token=refresh-token")
		resp, err := s.sut.GenerateToken(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return response on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		out := &authdomain.GenerateTokenOutput{
			AccessToken:           "new-access-token",
			AccessTokenExpiresAt:  9999,
			RefreshToken:          "new-refresh-token",
			RefreshTokenExpiresAt: 99999,
		}
		s.mockCmd.EXPECT().GenerateToken(ctx, "refresh-token").Return(out, nil)
		// act
		req := connect.NewRequest(&iamv1.GenerateTokenRequest{})
		req.Header().Set("Cookie", "iam_refresh_token=refresh-token")
		resp, err := s.sut.GenerateToken(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "new-access-token", resp.Msg.AccessToken)
		// Rotated refresh token ships in the cookie, not the body.
		assert.Empty(t, resp.Msg.RefreshToken)
		assert.Contains(t, resp.Header().Get("Set-Cookie"), "iam_refresh_token=new-refresh-token")
	})

	t.Run("read and write app-specific cookie from X-App-Name header", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		out := &authdomain.GenerateTokenOutput{
			AccessToken:           "new-access-token",
			AccessTokenExpiresAt:  9999,
			RefreshToken:          "new-refresh-token",
			RefreshTokenExpiresAt: 99999,
		}
		s.mockCmd.EXPECT().GenerateToken(ctx, "refresh-token").Return(out, nil)
		// act
		req := connect.NewRequest(&iamv1.GenerateTokenRequest{})
		req.Header().Set("X-App-Name", "wms")
		req.Header().Set("Cookie", "wms_refresh_token=refresh-token")
		resp, err := s.sut.GenerateToken(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Contains(t, resp.Header().Get("Set-Cookie"), "wms_refresh_token=new-refresh-token")
		assert.NotContains(t, resp.Header().Get("Set-Cookie"), "iam_refresh_token")
	})
}

func TestAuthHandler_ExchangeToken(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_auth_domain.MockAuthCommandPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_auth_domain.NewMockAuthCommandPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, sameSite: http.SameSiteLaxMode}, mockCmd: cmd}
	}

	t.Run("return error when command fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockCmd.EXPECT().ExchangeToken(ctx, authdomain.ExchangeTokenInput{AccessToken: "acc", OrgCode: "ORG001"}).
			Return(nil, errors.New("org not found"))
		// act
		resp, err := s.sut.ExchangeToken(ctx, connect.NewRequest(&iamv1.ExchangeTokenRequest{AccessToken: "acc", OrgCode: "ORG001"}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return response on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		out := &authdomain.ExchangeTokenOutput{AccessToken: "org-token", AccessTokenExpiresAt: 9999}
		s.mockCmd.EXPECT().ExchangeToken(ctx, authdomain.ExchangeTokenInput{AccessToken: "acc", OrgCode: "ORG001"}).
			Return(out, nil)
		// act
		resp, err := s.sut.ExchangeToken(ctx, connect.NewRequest(&iamv1.ExchangeTokenRequest{AccessToken: "acc", OrgCode: "ORG001"}))
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "org-token", resp.Msg.AccessToken)
	})
}

func TestAuthHandler_Logout(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_auth_domain.MockAuthCommandPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_auth_domain.NewMockAuthCommandPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, sameSite: http.SameSiteLaxMode}, mockCmd: cmd}
	}

	t.Run("return ok even when command fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockCmd.EXPECT().Logout(ctx, "refresh-token").Return(errors.New("token not found"))
		// act
		req := connect.NewRequest(&iamv1.LogoutRequest{})
		req.Header().Set("Cookie", "iam_refresh_token=refresh-token")
		resp, err := s.sut.Logout(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.NotNil(t, resp)
	})

	t.Run("return ok on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockCmd.EXPECT().Logout(ctx, "refresh-token").Return(nil)
		// act
		req := connect.NewRequest(&iamv1.LogoutRequest{})
		req.Header().Set("Cookie", "iam_refresh_token=refresh-token")
		resp, err := s.sut.Logout(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.NotNil(t, resp)
		// The refresh cookie is expired on logout (Max-Age=0).
		assert.Contains(t, resp.Header().Get("Set-Cookie"), "iam_refresh_token=")
		assert.Contains(t, resp.Header().Get("Set-Cookie"), "Max-Age=0")
	})
}
