package kafka

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

// Default backoff bounds for re-subscribing after an unrecoverable error.
const (
	defaultBaseDelay = time.Second
	defaultMaxDelay  = 30 * time.Second
)

// Subscription binds a SubscribeConfig to the Handler that processes its
// messages, plus optional per-subscription Options, for use with
// RunSubscriptions.
type Subscription struct {
	Config  SubscribeConfig
	Handler Handler
	Options SubscriptionOptions
}

// SubscriptionOptions tunes how a single subscription's handler is run.
//
// Retry vs batching: retry re-invokes the handler with the SAME first message.
// Handlers that pull a batch via NextFunc are NOT safely retryable (NextFunc
// keeps consuming new records across attempts), so leave MaxAttempts at its
// default for batch handlers and rely on Kafka redelivery instead. Retry is
// meant for single-message (or idempotent) handlers.
type SubscriptionOptions struct {
	// MaxAttempts is the total number of times the handler is invoked for a
	// message before giving up. 0 or 1 means no retry (a handler error leaves
	// the offset uncommitted, so Kafka redelivers). When > 1, the handler is
	// retried up to MaxAttempts with AttemptDelay between tries; after the final
	// attempt fails the error is logged and the message is acked (skipped) so
	// the stream keeps moving — inspect the logs to handle it out of band.
	MaxAttempts int

	// AttemptDelay is the wait between handler attempts (only used when
	// MaxAttempts > 1).
	AttemptDelay time.Duration
}

// RunOption configures RunSubscriptions.
type RunOption func(*runConfig)

type runConfig struct {
	baseDelay time.Duration
	maxDelay  time.Duration
	logger    *slog.Logger
}

// WithBackoff overrides the re-subscribe backoff bounds (defaults: 1s base, 30s
// ceiling).
func WithBackoff(base, max time.Duration) RunOption {
	return func(c *runConfig) { c.baseDelay, c.maxDelay = base, max }
}

// WithLogger sets the logger for retry diagnostics (default slog.Default()).
func WithLogger(l *slog.Logger) RunOption {
	return func(c *runConfig) { c.logger = l }
}

// RunSubscriptions runs every subscription concurrently — each on its own
// goroutine with capped exponential-backoff re-subscription — and blocks until
// ctx is cancelled.
//
// Subscriptions are isolated: they share only the parent ctx, so an
// unrecoverable error in one retries on its own loop without disturbing the
// others. All of them stop together only when ctx is cancelled (shutdown).
// Every per-subscription error is handled internally, so the call always
// returns nil — a caller can simply `return kafka.RunSubscriptions(...)`.
func RunSubscriptions(ctx context.Context, s Subscriber, subs []Subscription, opts ...RunOption) error {
	cfg := runConfig{baseDelay: defaultBaseDelay, maxDelay: defaultMaxDelay, logger: slog.Default()}
	for _, opt := range opts {
		opt(&cfg)
	}

	var wg sync.WaitGroup
	wg.Add(len(subs))
	for _, sub := range subs {
		// Wrap the handler with retry per its Options. This defaults to off, so
		// subscriptions that set no Options behave exactly as before.
		sub.Handler = withRetry(sub.Handler, sub.Options, cfg.logger)
		go func() {
			defer wg.Done()
			subscribeWithRetry(ctx, s, sub, cfg)
		}()
	}
	wg.Wait()
	return nil
}

// withRetry wraps h so that a failing handler is retried up to opts.MaxAttempts
// with opts.AttemptDelay between tries. After the final attempt fails the error
// is logged and the wrapper returns nil — committing (skipping) the message so
// the stream continues; the operator handles the logged failure out of band.
// When MaxAttempts <= 1 the handler is returned unchanged (a handler error then
// leaves the offset uncommitted and Kafka redelivers, the default behavior).
func withRetry(h Handler, opts SubscriptionOptions, logger *slog.Logger) Handler {
	if opts.MaxAttempts <= 1 {
		return h
	}
	return func(ctx context.Context, msg Message, next NextFunc) error {
		var err error
		for attempt := 1; attempt <= opts.MaxAttempts; attempt++ {
			if err = h(ctx, msg, next); err == nil {
				return nil
			}
			if attempt == opts.MaxAttempts {
				break
			}
			logger.Warn("kafka: handler failed, retrying",
				"topic", msg.Topic, "attempt", attempt, "max", opts.MaxAttempts, "err", err)
			select {
			case <-ctx.Done():
				return ctx.Err() // shutdown → don't commit, leave for redelivery
			case <-time.After(opts.AttemptDelay):
			}
		}
		logger.Error("kafka: handler failed after all attempts, skipping message",
			"topic", msg.Topic, "attempts", opts.MaxAttempts, "err", err)
		return nil // ack/skip so the stream keeps moving
	}
}

// subscribeWithRetry runs Subscribe and, on an unrecoverable error, re-subscribes
// with capped exponential backoff so the subscription survives transient Kafka
// failures. It returns only when ctx is cancelled (shutdown) or Subscribe ends
// gracefully (nil — e.g. the client was closed). A subscription that stayed
// healthy for at least maxDelay before failing resets the backoff so a later
// transient failure retries promptly instead of waiting the full ceiling.
func subscribeWithRetry(ctx context.Context, s Subscriber, sub Subscription, cfg runConfig) {
	attempt := 0
	for {
		start := time.Now()
		err := s.Subscribe(ctx, sub.Config, sub.Handler)
		if ctx.Err() != nil {
			return // shutdown
		}
		if err == nil {
			return // graceful end without shutdown — nothing to retry
		}
		if time.Since(start) >= cfg.maxDelay {
			attempt = 0
		}

		delay := backoff(cfg.baseDelay, cfg.maxDelay, attempt)
		attempt++
		cfg.logger.Error("kafka: subscription failed, retrying",
			"topic", sub.Config.Topic, "delay", delay, "err", err)

		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
		}
	}
}

// backoff returns base * 2^attempt, capped at max (and guarded against shift
// overflow).
func backoff(base, max time.Duration, attempt int) time.Duration {
	if attempt > 16 {
		return max
	}
	delay := base << attempt
	if delay <= 0 || delay > max {
		return max
	}
	return delay
}
