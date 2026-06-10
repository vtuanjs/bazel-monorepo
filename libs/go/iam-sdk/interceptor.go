package iamsdk

import (
	"context"

	"connectrpc.com/connect"
)

// secretKeyHeader must match the header the IAM server reads
// (apps/iam-service/cmd/api/auth.go: req.Header().Get("secret-key")).
const secretKeyHeader = "secret-key"

// secretKeyInterceptor sets the shared read key on every outgoing unary request.
func secretKeyInterceptor(secretKey string) connect.UnaryInterceptorFunc {
	return connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			if req.Spec().IsClient {
				req.Header().Set(secretKeyHeader, secretKey)
			}
			return next(ctx, req)
		}
	})
}
