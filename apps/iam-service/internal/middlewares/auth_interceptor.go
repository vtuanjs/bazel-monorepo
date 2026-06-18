package middleware

import (
	"context"
	"strings"

	"connectrpc.com/connect"
	gojwt "github.com/golang-jwt/jwt/v5"

	cserver "github.com/vtuanjsorg/monorepo/libs/go/cserver"
	libjwt "github.com/vtuanjsorg/monorepo/libs/go/jwt"
)

// NewAuthWithPublicProcedures returns a ConnectRPC interceptor that validates JWT
// for all procedures except those listed in publicProcedures (e.g. Login, Refresh).
func NewAuthWithPublicProcedures(secret string, publicProcedures ...string) connect.UnaryInterceptorFunc {
	public := make(map[string]struct{}, len(publicProcedures))
	for _, p := range publicProcedures {
		public[p] = struct{}{}
	}
	key := []byte(secret)

	return connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			if _, ok := public[req.Spec().Procedure]; ok {
				return next(ctx, req)
			}

			authHeader := req.Header().Get("Authorization")
			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
				return nil, connect.NewError(connect.CodeUnauthenticated, nil)
			}

			cl := &libjwt.Claims{}
			tok, err := gojwt.ParseWithClaims(parts[1], cl, func(t *gojwt.Token) (any, error) {
				if _, ok := t.Method.(*gojwt.SigningMethodHMAC); !ok {
					return nil, connect.NewError(connect.CodeUnauthenticated, nil)
				}
				return key, nil
			})
			if err != nil || !tok.Valid || cl.Kind != "ACCESS" {
				return nil, connect.NewError(connect.CodeUnauthenticated, nil)
			}

			ctx = cserver.SetAuthClaims(ctx, cl.Subject, cl.ID, cl.Role)
			return next(ctx, req)
		}
	})
}

// NewRequireRole returns a ConnectRPC interceptor that aborts with CodePermissionDenied
// unless the authenticated user holds at least one of the given org roles.
func NewRequireRole(roles ...string) connect.UnaryInterceptorFunc {
	allowed := make(map[string]struct{}, len(roles))
	for _, r := range roles {
		allowed[r] = struct{}{}
	}

	return connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			for _, r := range cserver.OrgRolesFromCtx(ctx) {
				if _, ok := allowed[r]; ok {
					return next(ctx, req)
				}
			}
			return nil, connect.NewError(connect.CodePermissionDenied, nil)
		}
	})
}

// NewRequireInternal returns a ConnectRPC interceptor that aborts with CodePermissionDenied
// unless the authenticated user's JWT contains a non-empty role.
func NewRequireInternal() connect.UnaryInterceptorFunc {
	return connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			if cserver.RoleFromCtx(ctx) == "" {
				return nil, connect.NewError(connect.CodePermissionDenied, nil)
			}
			return next(ctx, req)
		}
	})
}
