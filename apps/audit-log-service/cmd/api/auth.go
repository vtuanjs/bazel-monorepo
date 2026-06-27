package main

import (
	"context"

	"connectrpc.com/connect"
)

// buildAuthInterceptor guards every ConnectRPC procedure with a shared service
// secret presented in the "secret-key" header. (Liveness/readiness are plain GET
// routes outside this chain.) An empty configured secret rejects every call, so
// an unset secret can't be bypassed.
func buildAuthInterceptor(secretService string) connect.HandlerOption {
	return connect.WithInterceptors(connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			if secretService == "" || req.Header().Get("secret-key") != secretService {
				return nil, connect.NewError(connect.CodeUnauthenticated, nil)
			}
			return next(ctx, req)
		}
	}))
}
