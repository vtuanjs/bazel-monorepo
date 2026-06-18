package middleware

import (
	"context"
	"errors"
	"sync"
	"time"

	"connectrpc.com/connect"
)

type bucket struct {
	mu       sync.Mutex
	tokens   float64
	lastSeen time.Time
}

// NewRateLimiter returns a ConnectRPC unary interceptor that limits requests per
// client IP using a token bucket algorithm. rate is the number of tokens
// replenished per second; burst is the maximum capacity. Exhausted callers get
// CodeResourceExhausted. The client IP comes from the RPC peer (req.Peer().Addr).
func NewRateLimiter(rate, burst float64) connect.UnaryInterceptorFunc {
	var buckets sync.Map

	return connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			ip := req.Peer().Addr

			v, _ := buckets.LoadOrStore(ip, &bucket{tokens: burst, lastSeen: time.Now()})
			b := v.(*bucket)

			b.mu.Lock()
			now := time.Now()
			elapsed := now.Sub(b.lastSeen).Seconds()
			b.tokens = min(burst, b.tokens+elapsed*rate)
			b.lastSeen = now

			if b.tokens < 1 {
				b.mu.Unlock()
				return nil, connect.NewError(connect.CodeResourceExhausted, errors.New("too many requests"))
			}
			b.tokens--
			b.mu.Unlock()

			return next(ctx, req)
		}
	})
}
