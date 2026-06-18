package middleware

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	iamv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/iam/v1"
)

func TestNewRateLimiter(t *testing.T) {
	t.Parallel()

	okNext := connect.UnaryFunc(func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
		return connect.NewResponse(&iamv1.LoginResponse{}), nil
	})

	t.Run("allow request within burst limit", func(t *testing.T) {
		wrapped := NewRateLimiter(10, 5)(okNext)
		resp, err := wrapped(context.Background(), connect.NewRequest(&iamv1.LoginRequest{}))
		assert.Nil(t, err)
		assert.NotNil(t, resp)
	})

	t.Run("return resource exhausted when burst is exhausted", func(t *testing.T) {
		// rate=0, burst=1: no replenishment, so the second call to the same
		// limiter (same peer) runs out of tokens.
		wrapped := NewRateLimiter(0, 1)(okNext)

		resp, err := wrapped(context.Background(), connect.NewRequest(&iamv1.LoginRequest{}))
		assert.Nil(t, err)
		assert.NotNil(t, resp)

		resp, err = wrapped(context.Background(), connect.NewRequest(&iamv1.LoginRequest{}))
		assert.Nil(t, resp)
		var connectErr *connect.Error
		assert.ErrorAs(t, err, &connectErr)
		assert.Equal(t, connect.CodeResourceExhausted, connectErr.Code())
	})
}
