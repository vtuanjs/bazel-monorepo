package retry_test

import (
	"errors"
	"testing"
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/retry"
)

func TestDo(t *testing.T) {
	t.Parallel()

	t.Run("returns nil on first success", func(t *testing.T) {
		calls := 0
		err := retry.Do(3, time.Millisecond, func() error {
			calls++
			return nil
		})
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}
		if calls != 1 {
			t.Fatalf("expected 1 call, got %d", calls)
		}
	})

	t.Run("retries on error and succeeds on second attempt", func(t *testing.T) {
		calls := 0
		sentinel := errors.New("transient")
		err := retry.Do(3, time.Millisecond, func() error {
			calls++
			if calls < 2 {
				return sentinel
			}
			return nil
		})
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}
		if calls != 2 {
			t.Fatalf("expected 2 calls, got %d", calls)
		}
	})

	t.Run("returns last error after all attempts exhausted", func(t *testing.T) {
		sentinel := errors.New("permanent")
		calls := 0
		err := retry.Do(3, time.Millisecond, func() error {
			calls++
			return sentinel
		})
		if !errors.Is(err, sentinel) {
			t.Fatalf("expected sentinel error, got %v", err)
		}
		if calls != 3 {
			t.Fatalf("expected 3 calls, got %d", calls)
		}
	})

	t.Run("single attempt does not retry", func(t *testing.T) {
		calls := 0
		sentinel := errors.New("err")
		err := retry.Do(1, time.Millisecond, func() error {
			calls++
			return sentinel
		})
		if !errors.Is(err, sentinel) {
			t.Fatalf("expected sentinel error, got %v", err)
		}
		if calls != 1 {
			t.Fatalf("expected 1 call, got %d", calls)
		}
	})

	t.Run("zero max attempts returns nil with no calls", func(t *testing.T) {
		calls := 0
		err := retry.Do(0, time.Millisecond, func() error {
			calls++
			return errors.New("should not be called")
		})
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}
		if calls != 0 {
			t.Fatalf("expected 0 calls, got %d", calls)
		}
	})
}
