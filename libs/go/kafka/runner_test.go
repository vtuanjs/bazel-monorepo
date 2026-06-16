package kafka

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// discardLogger silences retry diagnostics during tests.
var discardLogger = slog.New(slog.DiscardHandler)

// stubSubscriber records Subscribe calls and returns a scripted error per call.
// It is safe for the concurrent calls RunSubscriptions makes.
type stubSubscriber struct {
	mu      sync.Mutex
	results []error  // returned in order; nil (graceful) once exhausted
	topics  []string // topic of every Subscribe call, in call order
}

func (s *stubSubscriber) Subscribe(_ context.Context, cfg SubscribeConfig, _ Handler) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.topics = append(s.topics, cfg.Topic)
	var err error
	if len(s.results) > 0 {
		err = s.results[0]
		s.results = s.results[1:]
	}
	return err
}

func (s *stubSubscriber) calls() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.topics)
}

const tinyDelay = time.Millisecond

func TestBackoff(t *testing.T) {
	t.Parallel()
	const base, max = time.Second, 30 * time.Second

	t.Run("return base delay on the first attempt", func(t *testing.T) {
		assert.Equal(t, base, backoff(base, max, 0))
	})

	t.Run("double the delay each attempt", func(t *testing.T) {
		assert.Equal(t, 2*time.Second, backoff(base, max, 1))
		assert.Equal(t, 4*time.Second, backoff(base, max, 2))
	})

	t.Run("cap at max delay for large attempts", func(t *testing.T) {
		assert.Equal(t, max, backoff(base, max, 10))
		assert.Equal(t, max, backoff(base, max, 100)) // guards shift overflow
	})
}

func TestSubscribeWithRetry(t *testing.T) {
	t.Parallel()
	cfg := runConfig{baseDelay: tinyDelay, maxDelay: tinyDelay, logger: discardLogger}
	sub := Subscription{Config: SubscribeConfig{Topic: "t"}}

	t.Run("re-subscribe after an error then exit on graceful return", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		// arrange — first Subscribe fails (transient), retry succeeds gracefully.
		s := &stubSubscriber{results: []error{errors.New("transient")}}
		// act
		subscribeWithRetry(ctx, s, sub, cfg)
		// assert — exactly two calls: the failure and the successful retry
		assert.Equal(t, 2, s.calls())
	})

	t.Run("stop without retrying when ctx is cancelled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel() // cancelled before the first Subscribe returns
		// arrange — Subscribe errors once; the cancelled ctx short-circuits the loop
		s := &stubSubscriber{results: []error{errors.New("read failed")}}
		// act
		subscribeWithRetry(ctx, s, sub, cfg)
		// assert — no retry after cancellation
		assert.Equal(t, 1, s.calls())
	})
}

func TestWithRetry(t *testing.T) {
	t.Parallel()
	msg := Message{Topic: "t"}

	// countingHandler returns the scripted errors in order, then nil, and
	// records how many times it was invoked.
	countingHandler := func(errs ...error) (Handler, *int) {
		calls := 0
		h := func(_ context.Context, _ Message, _ NextFunc) error {
			var err error
			if calls < len(errs) {
				err = errs[calls]
			}
			calls++
			return err
		}
		return h, &calls
	}

	t.Run("invoke the handler once when MaxAttempts <= 1 and surface its error", func(t *testing.T) {
		// arrange — no wrapping: a handler error is returned (→ redelivery)
		h, calls := countingHandler(errors.New("boom"))
		wrapped := withRetry(h, SubscriptionOptions{MaxAttempts: 1}, discardLogger)
		// act
		err := wrapped(context.Background(), msg, nil)
		// assert
		assert.Error(t, err)
		assert.Equal(t, 1, *calls)
	})

	t.Run("return nil without retrying when the handler succeeds", func(t *testing.T) {
		// arrange
		h, calls := countingHandler() // never errors
		wrapped := withRetry(h, SubscriptionOptions{MaxAttempts: 3, AttemptDelay: tinyDelay}, discardLogger)
		// act
		err := wrapped(context.Background(), msg, nil)
		// assert
		assert.Nil(t, err)
		assert.Equal(t, 1, *calls)
	})

	t.Run("retry then succeed", func(t *testing.T) {
		// arrange — fails twice, succeeds on the third attempt
		h, calls := countingHandler(errors.New("e1"), errors.New("e2"))
		wrapped := withRetry(h, SubscriptionOptions{MaxAttempts: 3, AttemptDelay: tinyDelay}, discardLogger)
		// act
		err := wrapped(context.Background(), msg, nil)
		// assert
		assert.Nil(t, err)
		assert.Equal(t, 3, *calls)
	})

	t.Run("ack (return nil) after exhausting all attempts", func(t *testing.T) {
		// arrange — always fails
		h, calls := countingHandler(errors.New("e1"), errors.New("e2"), errors.New("e3"))
		wrapped := withRetry(h, SubscriptionOptions{MaxAttempts: 3, AttemptDelay: tinyDelay}, discardLogger)
		// act
		err := wrapped(context.Background(), msg, nil)
		// assert — exhausted: logged and skipped, so nil is returned to commit
		assert.Nil(t, err)
		assert.Equal(t, 3, *calls)
	})

	t.Run("stop retrying when ctx is cancelled mid-delay", func(t *testing.T) {
		// arrange — handler keeps failing; ctx is cancelled so the delay aborts
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		h, calls := countingHandler(errors.New("e1"), errors.New("e2"), errors.New("e3"))
		wrapped := withRetry(h, SubscriptionOptions{MaxAttempts: 3, AttemptDelay: time.Hour}, discardLogger)
		// act
		err := wrapped(ctx, msg, nil)
		// assert — first attempt fails, the cancelled delay returns the ctx error
		assert.ErrorIs(t, err, context.Canceled)
		assert.Equal(t, 1, *calls)
	})
}

func TestRunSubscriptions(t *testing.T) {
	t.Parallel()

	t.Run("return nil after running every subscription to graceful completion", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		// arrange — both subscriptions end gracefully (no scripted errors)
		s := &stubSubscriber{}
		subs := []Subscription{
			{Config: SubscribeConfig{Topic: "a"}},
			{Config: SubscribeConfig{Topic: "b"}},
		}
		// act
		err := RunSubscriptions(ctx, s, subs, WithBackoff(tinyDelay, tinyDelay), WithLogger(discardLogger))
		// assert
		assert.Nil(t, err)
		assert.Equal(t, 2, s.calls())
		assert.ElementsMatch(t, []string{"a", "b"}, s.topics)
	})
}
