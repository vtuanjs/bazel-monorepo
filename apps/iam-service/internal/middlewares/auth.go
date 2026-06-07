package middleware

import (
	"context"
	"net/http"
	"strings"

	"connectrpc.com/connect"
	jwt "github.com/golang-jwt/jwt/v5"

	cserver "github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

type jwtClaims struct {
	Roles      []string `json:"roles"`
	Kind       string   `json:"kind"`
	IsInternal bool     `json:"is_internal"`
	jwt.RegisteredClaims
}

// Auth validates a Bearer JWT on every request and stores claims in the context.
// Requests without a valid access token receive 401 Unauthorized.
func Auth(secret string) func(http.Handler) http.Handler {
	key := []byte(secret)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			cl := &jwtClaims{}
			tok, err := jwt.ParseWithClaims(parts[1], cl, func(t *jwt.Token) (any, error) {
				if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, jwt.ErrSignatureInvalid
				}
				return key, nil
			})
			if err != nil || !tok.Valid || cl.Kind != "ACCESS" {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			ctx := cserver.SetAuthClaims(r.Context(), cl.Subject, cl.ID, cl.Roles, cl.IsInternal)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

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

			cl := &jwtClaims{}
			tok, err := jwt.ParseWithClaims(parts[1], cl, func(t *jwt.Token) (any, error) {
				if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, connect.NewError(connect.CodeUnauthenticated, nil)
				}
				return key, nil
			})
			if err != nil || !tok.Valid || cl.Kind != "ACCESS" {
				return nil, connect.NewError(connect.CodeUnauthenticated, nil)
			}

			ctx = cserver.SetAuthClaims(ctx, cl.Subject, cl.ID, cl.Roles, cl.IsInternal)
			return next(ctx, req)
		}
	})
}

// NewRequireRole returns a ConnectRPC interceptor that aborts with CodePermissionDenied
// unless the authenticated user holds at least one of the given roles.
func NewRequireRole(roles ...string) connect.UnaryInterceptorFunc {
	allowed := make(map[string]struct{}, len(roles))
	for _, r := range roles {
		allowed[r] = struct{}{}
	}

	return connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			for _, r := range cserver.RolesFromCtx(ctx) {
				if _, ok := allowed[r]; ok {
					return next(ctx, req)
				}
			}
			return nil, connect.NewError(connect.CodePermissionDenied, nil)
		}
	})
}

// NewRequireInternal returns a ConnectRPC interceptor that aborts with CodePermissionDenied
// unless the authenticated user's JWT contains is_internal=true.
func NewRequireInternal() connect.UnaryInterceptorFunc {
	return connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			if !cserver.IsInternalFromCtx(ctx) {
				return nil, connect.NewError(connect.CodePermissionDenied, nil)
			}
			return next(ctx, req)
		}
	})
}
