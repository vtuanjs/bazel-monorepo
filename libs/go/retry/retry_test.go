package retry

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestDo(t *testing.T) {
	t.Parallel()

	t.Run("returns nil on first success", func(t *testing.T) {
		calls := 0
		err := Do(3, time.Millisecond, func() error {
			calls++
			return nil
		})
		assert.NoError(t, err)
		assert.Equal(t, 1, calls)
	})

	t.Run("retries on error and succeeds on second attempt", func(t *testing.T) {
		calls := 0
		sentinel := errors.New("transient")
		err := Do(3, time.Millisecond, func() error {
			calls++
			if calls < 2 {
				return sentinel
			}
			return nil
		})
		assert.NoError(t, err)
		assert.Equal(t, 2, calls)
	})

	t.Run("returns last error after all attempts exhausted", func(t *testing.T) {
		sentinel := errors.New("permanent")
		calls := 0
		err := Do(3, time.Millisecond, func() error {
			calls++
			return sentinel
		})
		assert.ErrorIs(t, err, sentinel)
		assert.Equal(t, 3, calls)
	})

	t.Run("single attempt does not retry", func(t *testing.T) {
		calls := 0
		sentinel := errors.New("err")
		err := Do(1, time.Millisecond, func() error {
			calls++
			return sentinel
		})
		assert.ErrorIs(t, err, sentinel)
		assert.Equal(t, 1, calls)
	})

	t.Run("zero max attempts returns nil with no calls", func(t *testing.T) {
		calls := 0
		err := Do(0, time.Millisecond, func() error {
			calls++
			return errors.New("should not be called")
		})
		assert.NoError(t, err)
		assert.Equal(t, 0, calls)
	})
}
