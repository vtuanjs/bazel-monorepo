package database

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestWithRetry(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	stale := errs.NewConcurrentUpdateError("X_UPDATE_CONFLICT", "stale version", nil)

	t.Run("return nil when fn succeeds first time", func(t *testing.T) {
		// arrange
		calls := 0
		// act
		err := WithRetry(ctx, func() error { calls++; return nil })
		// assert
		assert.NoError(t, err)
		assert.Equal(t, 1, calls)
	})

	t.Run("return nil when concurrent update resolves on retry", func(t *testing.T) {
		// arrange
		calls := 0
		// act
		err := WithRetry(ctx, func() error {
			calls++
			if calls == 1 {
				return stale
			}
			return nil
		})
		// assert
		assert.NoError(t, err)
		assert.Equal(t, 2, calls)
	})

	t.Run("return wrapped concurrent update error after max attempts", func(t *testing.T) {
		// arrange
		calls := 0
		// act
		err := WithRetry(ctx, func() error { calls++; return stale })
		// assert
		assert.True(t, errs.IsConcurrentUpdateError(err))
		assert.ErrorContains(t, err, "after 3 attempts")
		assert.Equal(t, retryMaxAttempts, calls)
	})

	t.Run("return conflict error without retry", func(t *testing.T) {
		// arrange
		calls := 0
		// act
		err := WithRetry(ctx, func() error {
			calls++
			return errs.NewConflictError("X_ALREADY_ACTIVE", "already active", nil)
		})
		// assert
		assert.True(t, errs.IsKey(err, "X_ALREADY_ACTIVE"))
		assert.Equal(t, 1, calls)
	})

	t.Run("return ctx error when ctx is cancelled before retry", func(t *testing.T) {
		// arrange
		cctx, ccancel := context.WithCancel(ctx)
		calls := 0
		// act
		err := WithRetry(cctx, func() error { calls++; ccancel(); return stale })
		// assert
		assert.ErrorIs(t, err, context.Canceled)
		assert.Equal(t, 1, calls)
	})
}
