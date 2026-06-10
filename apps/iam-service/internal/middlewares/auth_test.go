package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"connectrpc.com/connect"
	gojwt "github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	iamv1 "github.com/vtuanjsorg/monorepo/libs/go/buf/iam/v1"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	libjwt "github.com/vtuanjsorg/monorepo/libs/go/jwt"
)

const testSecret = "test-secret-key"

// makeAccessToken creates a signed JWT with kind="ACCESS" for middleware tests.
func makeAccessToken(secret, userID, role string) string {
	cl := libjwt.Claims{
		Kind: "ACCESS",
		Role: role,
		RegisteredClaims: gojwt.RegisteredClaims{
			Subject:   userID,
			ID:        "test-jti",
			ExpiresAt: gojwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	tok, _ := gojwt.NewWithClaims(gojwt.SigningMethodHS256, cl).SignedString([]byte(secret))
	return tok
}

func TestAuth(t *testing.T) {
	t.Parallel()

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })

	t.Run("return 401 when Authorization header is absent", func(t *testing.T) {
		rec := httptest.NewRecorder()
		Auth(testSecret)(next).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("return 401 when Authorization is not Bearer", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Authorization", "Basic dXNlcjpwYXNz")
		Auth(testSecret)(next).ServeHTTP(rec, req)
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("return 401 when token is invalid", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Authorization", "Bearer not-a-valid-jwt")
		Auth(testSecret)(next).ServeHTTP(rec, req)
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("return 401 when token kind is not ACCESS", func(t *testing.T) {
		refreshToken := makeAccessToken(testSecret, "u1", "")
		// Swap kind to REFRESH
		cl := libjwt.Claims{
			Kind: "REFRESH",
			RegisteredClaims: gojwt.RegisteredClaims{
				Subject:   "u1",
				ExpiresAt: gojwt.NewNumericDate(time.Now().Add(time.Hour)),
			},
		}
		refreshToken, _ = gojwt.NewWithClaims(gojwt.SigningMethodHS256, cl).SignedString([]byte(testSecret))
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Authorization", "Bearer "+refreshToken)
		Auth(testSecret)(next).ServeHTTP(rec, req)
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("set auth claims in context and pass through with valid token", func(t *testing.T) {
		token := makeAccessToken(testSecret, "user-1", "ADMIN")
		var userID string
		handler := Auth(testSecret)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID = cserver.UserIDFromCtx(r.Context())
			w.WriteHeader(http.StatusOK)
		}))
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		handler.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "user-1", userID)
	})
}

func TestNewAuthWithPublicProcedures(t *testing.T) {
	t.Parallel()

	okNext := connect.UnaryFunc(func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
		return connect.NewResponse(&iamv1.LoginResponse{}), nil
	})

	t.Run("pass through public procedure without auth check", func(t *testing.T) {
		// req.Spec().Procedure returns "" for manually created requests
		interceptor := NewAuthWithPublicProcedures(testSecret, "")
		wrapped := interceptor(okNext)
		req := connect.NewRequest(&iamv1.LoginRequest{})
		resp, err := wrapped(context.Background(), req)
		assert.Nil(t, err)
		assert.NotNil(t, resp)
	})

	t.Run("return unauthenticated when no auth header", func(t *testing.T) {
		interceptor := NewAuthWithPublicProcedures(testSecret)
		wrapped := interceptor(okNext)
		req := connect.NewRequest(&iamv1.LoginRequest{})
		_, err := wrapped(context.Background(), req)
		assert.Error(t, err)
		var connectErr *connect.Error
		assert.ErrorAs(t, err, &connectErr)
		assert.Equal(t, connect.CodeUnauthenticated, connectErr.Code())
	})

	t.Run("return unauthenticated when token is invalid", func(t *testing.T) {
		interceptor := NewAuthWithPublicProcedures(testSecret)
		wrapped := interceptor(okNext)
		req := connect.NewRequest(&iamv1.LoginRequest{})
		req.Header().Set("Authorization", "Bearer bad-token")
		_, err := wrapped(context.Background(), req)
		assert.Error(t, err)
		var connectErr *connect.Error
		assert.ErrorAs(t, err, &connectErr)
		assert.Equal(t, connect.CodeUnauthenticated, connectErr.Code())
	})

	t.Run("set claims in context and pass through with valid token", func(t *testing.T) {
		token := makeAccessToken(testSecret, "u1", "ADMIN")
		var userID string
		authedNext := connect.UnaryFunc(func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			userID = cserver.UserIDFromCtx(ctx)
			return connect.NewResponse(&iamv1.LoginResponse{}), nil
		})
		interceptor := NewAuthWithPublicProcedures(testSecret)
		wrapped := interceptor(authedNext)
		req := connect.NewRequest(&iamv1.LoginRequest{})
		req.Header().Set("Authorization", "Bearer "+token)
		_, err := wrapped(context.Background(), req)
		assert.Nil(t, err)
		assert.Equal(t, "u1", userID)
	})
}

func TestNewRequireRole(t *testing.T) {
	t.Parallel()

	okNext := connect.UnaryFunc(func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
		return connect.NewResponse(&iamv1.LoginResponse{}), nil
	})

	t.Run("return permission denied when user has no roles", func(t *testing.T) {
		interceptor := NewRequireRole("ADMIN")
		wrapped := interceptor(okNext)
		req := connect.NewRequest(&iamv1.LoginRequest{})
		_, err := wrapped(context.Background(), req)
		var connectErr *connect.Error
		assert.ErrorAs(t, err, &connectErr)
		assert.Equal(t, connect.CodePermissionDenied, connectErr.Code())
	})

	t.Run("return permission denied when user does not have the required role", func(t *testing.T) {
		ctx := cserver.SetAuthClaims(context.Background(), "u1", "jti", []string{"VIEWER"}, "VIEWER")
		interceptor := NewRequireRole("ADMIN")
		wrapped := interceptor(okNext)
		req := connect.NewRequest(&iamv1.LoginRequest{})
		_, err := wrapped(ctx, req)
		var connectErr *connect.Error
		assert.ErrorAs(t, err, &connectErr)
		assert.Equal(t, connect.CodePermissionDenied, connectErr.Code())
	})

	t.Run("pass through when user has the required role", func(t *testing.T) {
		ctx := cserver.SetAuthClaims(context.Background(), "u1", "jti", []string{"ADMIN"}, "ADMIN")
		interceptor := NewRequireRole("ADMIN", "SUPER_ADMIN")
		wrapped := interceptor(okNext)
		req := connect.NewRequest(&iamv1.LoginRequest{})
		_, err := wrapped(ctx, req)
		assert.Nil(t, err)
	})
}

func TestNewRequireInternal(t *testing.T) {
	t.Parallel()

	okNext := connect.UnaryFunc(func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
		return connect.NewResponse(&iamv1.LoginResponse{}), nil
	})

	t.Run("return permission denied when role is empty", func(t *testing.T) {
		interceptor := NewRequireInternal()
		wrapped := interceptor(okNext)
		req := connect.NewRequest(&iamv1.LoginRequest{})
		_, err := wrapped(context.Background(), req)
		var connectErr *connect.Error
		assert.ErrorAs(t, err, &connectErr)
		assert.Equal(t, connect.CodePermissionDenied, connectErr.Code())
	})

	t.Run("pass through when role is set", func(t *testing.T) {
		ctx := cserver.SetAuthClaims(context.Background(), "u1", "jti", []string{}, "ADMIN")
		interceptor := NewRequireInternal()
		wrapped := interceptor(okNext)
		req := connect.NewRequest(&iamv1.LoginRequest{})
		_, err := wrapped(ctx, req)
		assert.Nil(t, err)
	})
}
