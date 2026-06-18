package middleware

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"
	gojwt "github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	libjwt "github.com/vtuanjsorg/monorepo/libs/go/jwt"
	iamv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/iam/v1"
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
		ctx := cserver.SetOrgContext(context.Background(), "", "", []string{"VIEWER"})
		interceptor := NewRequireRole("ADMIN")
		wrapped := interceptor(okNext)
		req := connect.NewRequest(&iamv1.LoginRequest{})
		_, err := wrapped(ctx, req)
		var connectErr *connect.Error
		assert.ErrorAs(t, err, &connectErr)
		assert.Equal(t, connect.CodePermissionDenied, connectErr.Code())
	})

	t.Run("pass through when user has the required role", func(t *testing.T) {
		ctx := cserver.SetOrgContext(context.Background(), "", "", []string{"ADMIN"})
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
		ctx := cserver.SetAuthClaims(context.Background(), "u1", "jti", "ADMIN")
		interceptor := NewRequireInternal()
		wrapped := interceptor(okNext)
		req := connect.NewRequest(&iamv1.LoginRequest{})
		_, err := wrapped(ctx, req)
		assert.Nil(t, err)
	})
}
