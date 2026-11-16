package transport

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/auth/usecase"
	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
	mock_org_repo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/mock"
	tokendomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/domain"
	mock_token_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/domain/mock"
	userdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	mock_user_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain/mock"
	sharedcrypto "github.com/vtuanjsorg/monorepo/libs/go/crypto"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	sharedjwt "github.com/vtuanjsorg/monorepo/libs/go/jwt"
	iamv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/iam/v1"
)

// The handler runs on the real auth Command; only the user/token repositories
// and the organization querier are mocked. Tokens are signed with testJWTCfg.

var testJWTCfg = sharedjwt.Config{
	Secret:     []byte("test-secret"),
	AccessTTL:  15 * time.Minute,
	RefreshTTL: 7 * 24 * time.Hour,
}

type testSuite struct {
	sut        *Handler
	mockUsers  *mock_user_domain.MockUserRepository
	mockTokens *mock_token_domain.MockTokenRepository
	mockOrgq   *mock_org_repo.MockQuerier
}

func newSuite(ctrl *gomock.Controller) *testSuite {
	users := mock_user_domain.NewMockUserRepository(ctrl)
	tokens := mock_token_domain.NewMockTokenRepository(ctrl)
	orgq := mock_org_repo.NewMockQuerier(ctrl)
	h := NewHandler(usecase.NewCommand(nil, users, tokens, testJWTCfg, orgq), http.SameSiteLaxMode)
	return &testSuite{sut: h, mockUsers: users, mockTokens: tokens, mockOrgq: orgq}
}

func newCtx(t *testing.T) context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func hashPassword(t *testing.T, pw string) string {
	h, err := sharedcrypto.Hash(pw)
	require.NoError(t, err)
	return h
}

func refreshToken(t *testing.T, in sharedjwt.AccessTokenInput) *sharedjwt.GeneratedToken {
	tok, err := sharedjwt.GenerateRefreshToken(testJWTCfg, in)
	require.NoError(t, err)
	return tok
}

func accessToken(t *testing.T, in sharedjwt.AccessTokenInput) string {
	tok, err := sharedjwt.GenerateAccessToken(testJWTCfg, in)
	require.NoError(t, err)
	return tok.Token
}

func storedToken(jti string) *tokendomain.Token {
	return &tokendomain.Token{ID: "tid", UserID: "user-1", JTI: jti, Kind: tokendomain.KindRefresh, ExpiresAt: time.Now().Add(time.Hour)}
}

func TestAuthHandler_Login(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	hashed := hashPassword(t, "pass")
	req := connect.NewRequest(&iamv1.LoginRequest{Username: "user@example.com", Password: "pass"})

	t.Run("return unauthenticated when user does not exist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockUsers.EXPECT().FindByEmail(gomock.Any(), "user@example.com").Return(nil, errors.New("not found"))
		// act
		resp, err := s.sut.Login(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err))
	})

	t.Run("return login code when credentials are valid", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		u := &userdomain.User{ID: "user-1", Password: hashed, Activated: true}
		s.mockUsers.EXPECT().FindByEmail(gomock.Any(), "user@example.com").Return(u, nil)
		var saved *userdomain.UserCode
		s.mockUsers.EXPECT().SaveCode(gomock.Any(), gomock.Any()).
			Do(func(_ context.Context, uc *userdomain.UserCode) { saved = uc }).Return(nil)
		// act
		resp, err := s.sut.Login(ctx, req)
		// assert
		require.NoError(t, err)
		assert.Equal(t, saved.Code, resp.Msg.Code)
		assert.Equal(t, saved.ExpiresAt.UnixMilli(), resp.Msg.Expired)
	})
}

func TestAuthHandler_LoginByCode(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.LoginByCodeRequest{Code: "login-code-1"})

	t.Run("return not found when code does not exist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockUsers.EXPECT().FindCode(gomock.Any(), "login-code-1", userdomain.CodeKindLoginCode).
			Return(nil, errs.NewNotFoundError("USER_CODE_NOT_FOUND", "not found", nil))
		// act
		resp, err := s.sut.LoginByCode(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	})

	t.Run("return tokens and orgs with refresh cookie when code is valid", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		uc := &userdomain.UserCode{ID: "c1", UserID: "user-1", Kind: userdomain.CodeKindLoginCode, ExpiresAt: time.Now().Add(time.Hour)}
		u := &userdomain.User{ID: "user-1", Email: "user@example.com", Role: userdomain.RoleUser, Activated: true}
		s.mockUsers.EXPECT().FindCode(gomock.Any(), "login-code-1", userdomain.CodeKindLoginCode).Return(uc, nil)
		s.mockUsers.EXPECT().MarkCodeUsed(gomock.Any(), "c1").Return(nil)
		s.mockUsers.EXPECT().GetUserByID(gomock.Any(), "user-1").Return(u, nil)
		s.mockTokens.EXPECT().SaveToken(gomock.Any(), gomock.Any()).Return(nil)
		s.mockOrgq.EXPECT().ListOrganizationsByUserID(gomock.Any(), gomock.Any(), orgdb.ListOrganizationsByUserIDParams{UserID: "user-1"}).
			Return([]orgdb.Organization{{ID: "org-1", Name: "Acme", Code: "ACM"}}, nil)
		// act
		resp, err := s.sut.LoginByCode(ctx, req)
		// assert
		require.NoError(t, err)
		assert.Equal(t, "user-1", resp.Msg.Id)
		assert.Equal(t, "USER", resp.Msg.Role)
		assert.NotEmpty(t, resp.Msg.Token)
		require.Len(t, resp.Msg.Orgs, 1)
		assert.Equal(t, "org-1", resp.Msg.Orgs[0].Id)
		assert.Equal(t, "ACM", resp.Msg.Orgs[0].Code)
		assert.Empty(t, resp.Msg.RefreshToken)
		assert.Contains(t, resp.Header().Get("Set-Cookie"), "iam_refresh_token=")
	})
}

func TestAuthHandler_DirectLogin(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	hashed := hashPassword(t, "pass")
	newReq := func() *connect.Request[iamv1.DirectLoginRequest] {
		return connect.NewRequest(&iamv1.DirectLoginRequest{Username: "user@example.com", Password: "pass"})
	}
	admin := func() *userdomain.User {
		return &userdomain.User{ID: "user-1", Email: "user@example.com", Password: hashed, Role: userdomain.RoleInternalAdmin, Activated: true}
	}

	t.Run("return permission denied when account is not active", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockUsers.EXPECT().FindByEmail(gomock.Any(), "user@example.com").
			Return(&userdomain.User{ID: "user-1", Password: hashed}, nil)
		// act
		resp, err := s.sut.DirectLogin(ctx, newReq())
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodePermissionDenied, connect.CodeOf(err))
	})

	t.Run("return tokens with refresh cookie when credentials are valid", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockUsers.EXPECT().FindByEmail(gomock.Any(), "user@example.com").Return(admin(), nil)
		s.mockTokens.EXPECT().SaveToken(gomock.Any(), gomock.Any()).Return(nil)
		// act
		resp, err := s.sut.DirectLogin(ctx, newReq())
		// assert
		require.NoError(t, err)
		assert.Equal(t, "user-1", resp.Msg.Id)
		assert.Equal(t, "user@example.com", resp.Msg.Email)
		assert.NotEmpty(t, resp.Msg.Token)
		assert.Empty(t, resp.Msg.Orgs)
		// Refresh token ships as an HttpOnly cookie, never in the body.
		assert.Empty(t, resp.Msg.RefreshToken)
		setCookie := resp.Header().Get("Set-Cookie")
		assert.Contains(t, setCookie, "iam_refresh_token=")
		assert.Contains(t, setCookie, "HttpOnly")
		// SameSite mode is taken from the configured handler value.
		assert.Contains(t, setCookie, "SameSite=Lax")
	})

	t.Run("use app-specific cookie name from X-App-Name header", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockUsers.EXPECT().FindByEmail(gomock.Any(), "user@example.com").Return(admin(), nil)
		s.mockTokens.EXPECT().SaveToken(gomock.Any(), gomock.Any()).Return(nil)
		req := newReq()
		req.Header().Set("X-App-Name", "wms")
		// act
		resp, err := s.sut.DirectLogin(ctx, req)
		// assert
		require.NoError(t, err)
		setCookie := resp.Header().Get("Set-Cookie")
		assert.Contains(t, setCookie, "wms_refresh_token=")
		assert.NotContains(t, setCookie, "iam_refresh_token")
	})
}

func TestAuthHandler_GenerateToken(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	activeUser := func() *userdomain.User { return &userdomain.User{ID: "user-1", Activated: true} }

	t.Run("return unauthenticated when refresh cookie is missing", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		// act
		resp, err := s.sut.GenerateToken(ctx, connect.NewRequest(&iamv1.GenerateTokenRequest{}))
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err))
	})

	t.Run("return rotated tokens with refresh cookie when refresh token is valid", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		rt := refreshToken(t, sharedjwt.AccessTokenInput{UserID: "user-1", Role: "INTERNAL_ADMIN"})
		s.mockTokens.EXPECT().GetTokenByJTI(gomock.Any(), rt.JTI).Return(storedToken(rt.JTI), nil)
		s.mockUsers.EXPECT().GetUserByID(gomock.Any(), "user-1").Return(activeUser(), nil)
		s.mockTokens.EXPECT().SaveToken(gomock.Any(), gomock.Any()).Return(nil)
		req := connect.NewRequest(&iamv1.GenerateTokenRequest{})
		req.Header().Set("Cookie", "iam_refresh_token="+rt.Token)
		// act
		resp, err := s.sut.GenerateToken(ctx, req)
		// assert
		require.NoError(t, err)
		assert.NotEmpty(t, resp.Msg.AccessToken)
		assert.NotZero(t, resp.Msg.AccessTokenExpiresAt)
		// Rotated refresh token ships in the cookie, not the body.
		assert.Empty(t, resp.Msg.RefreshToken)
		setCookie := resp.Header().Get("Set-Cookie")
		assert.Contains(t, setCookie, "iam_refresh_token=")
		assert.NotContains(t, setCookie, rt.Token)
	})

	t.Run("read and write app-specific cookie from X-App-Name header", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		rt := refreshToken(t, sharedjwt.AccessTokenInput{UserID: "user-1", Role: "INTERNAL_ADMIN"})
		s.mockTokens.EXPECT().GetTokenByJTI(gomock.Any(), rt.JTI).Return(storedToken(rt.JTI), nil)
		s.mockUsers.EXPECT().GetUserByID(gomock.Any(), "user-1").Return(activeUser(), nil)
		s.mockTokens.EXPECT().SaveToken(gomock.Any(), gomock.Any()).Return(nil)
		req := connect.NewRequest(&iamv1.GenerateTokenRequest{})
		req.Header().Set("X-App-Name", "wms")
		req.Header().Set("Cookie", "wms_refresh_token="+rt.Token)
		// act
		resp, err := s.sut.GenerateToken(ctx, req)
		// assert
		require.NoError(t, err)
		assert.Contains(t, resp.Header().Get("Set-Cookie"), "wms_refresh_token=")
		assert.NotContains(t, resp.Header().Get("Set-Cookie"), "iam_refresh_token")
	})
}

func TestAuthHandler_ExchangeToken(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	byCode := orgdb.GetOrganizationByCodeParams{Code: "ORG001"}

	t.Run("return not found when organization does not exist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		acc := accessToken(t, sharedjwt.AccessTokenInput{UserID: "user-1", Role: "USER"})
		s.mockOrgq.EXPECT().GetOrganizationByCode(gomock.Any(), gomock.Any(), byCode).Return(nil, nil)
		// act
		resp, err := s.sut.ExchangeToken(ctx, connect.NewRequest(&iamv1.ExchangeTokenRequest{AccessToken: acc, OrgCode: "ORG001"}))
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	})

	t.Run("return org-scoped tokens with refresh cookie when user is a member", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		acc := accessToken(t, sharedjwt.AccessTokenInput{UserID: "user-1", Role: "USER"})
		s.mockOrgq.EXPECT().GetOrganizationByCode(gomock.Any(), gomock.Any(), byCode).
			Return(&orgdb.Organization{ID: "org-1", Code: "ORG001"}, nil)
		s.mockOrgq.EXPECT().GetOrgMemberByUserAndOrg(gomock.Any(), gomock.Any(), orgdb.GetOrgMemberByUserAndOrgParams{UserID: "user-1", OrgID: "org-1"}).
			Return(&orgdb.OrgMember{ID: "m1"}, nil)
		s.mockOrgq.EXPECT().ListRoleIDsByMember(gomock.Any(), gomock.Any(), orgdb.ListRoleIDsByMemberParams{OrgMemberID: "m1"}).
			Return([]string{"role-1"}, nil)
		s.mockTokens.EXPECT().SaveToken(gomock.Any(), gomock.Any()).Return(nil)
		// act
		resp, err := s.sut.ExchangeToken(ctx, connect.NewRequest(&iamv1.ExchangeTokenRequest{AccessToken: acc, OrgCode: "ORG001"}))
		// assert
		require.NoError(t, err)
		parsed, perr := sharedjwt.ParseJTI(testJWTCfg.Secret, resp.Msg.AccessToken)
		require.NoError(t, perr)
		assert.Equal(t, "org-1", parsed.OrgID)
		assert.Equal(t, []string{"role-1"}, parsed.OrgRoles)
		assert.Empty(t, resp.Msg.RefreshToken)
		assert.Contains(t, resp.Header().Get("Set-Cookie"), "iam_refresh_token=")
	})
}

func TestAuthHandler_Authenticate(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)

	t.Run("return unauthenticated when token is not an access token", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		rt := refreshToken(t, sharedjwt.AccessTokenInput{UserID: "user-1"})
		// act
		resp, err := s.sut.Authenticate(ctx, connect.NewRequest(&iamv1.AuthenticateRequest{AccessToken: rt.Token}))
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err))
	})

	t.Run("return claims when access token is valid", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		acc := accessToken(t, sharedjwt.AccessTokenInput{UserID: "user-1", Role: "USER", OrgID: "org-1", OrgCode: "ORG001", OrgRoles: []string{"role-1"}})
		// act
		resp, err := s.sut.Authenticate(ctx, connect.NewRequest(&iamv1.AuthenticateRequest{AccessToken: acc}))
		// assert
		require.NoError(t, err)
		assert.Equal(t, "user-1", resp.Msg.UserId)
		assert.NotEmpty(t, resp.Msg.Jti)
		assert.Equal(t, "USER", resp.Msg.Role)
		assert.Equal(t, "org-1", resp.Msg.OrgId)
		assert.Equal(t, "ORG001", resp.Msg.OrgCode)
		assert.Equal(t, []string{"role-1"}, resp.Msg.OrgRoles)
	})
}

func TestAuthHandler_Logout(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)

	t.Run("return ok and clear cookie when refresh token is invalid", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		req := connect.NewRequest(&iamv1.LogoutRequest{})
		req.Header().Set("Cookie", "iam_refresh_token=not-a-jwt")
		// act
		resp, err := s.sut.Logout(ctx, req)
		// assert
		require.NoError(t, err)
		assert.Contains(t, resp.Header().Get("Set-Cookie"), "Max-Age=0")
	})

	t.Run("revoke token and clear cookie when refresh token is valid", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		rt := refreshToken(t, sharedjwt.AccessTokenInput{UserID: "user-1"})
		s.mockTokens.EXPECT().GetTokenByJTI(gomock.Any(), rt.JTI).Return(storedToken(rt.JTI), nil)
		s.mockTokens.EXPECT().SaveToken(gomock.Any(), gomock.Any()).
			Do(func(_ context.Context, tok *tokendomain.Token) { assert.NotNil(t, tok.RevokedAt) }).Return(nil)
		req := connect.NewRequest(&iamv1.LogoutRequest{})
		req.Header().Set("Cookie", "iam_refresh_token="+rt.Token)
		// act
		resp, err := s.sut.Logout(ctx, req)
		// assert
		require.NoError(t, err)
		// The refresh cookie is expired on logout (Max-Age=0).
		assert.Contains(t, resp.Header().Get("Set-Cookie"), "iam_refresh_token=")
		assert.Contains(t, resp.Header().Get("Set-Cookie"), "Max-Age=0")
	})
}
