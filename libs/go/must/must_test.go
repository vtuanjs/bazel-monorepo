package must

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMust(t *testing.T) {
	t.Parallel()

	t.Run("returns value when err is nil", func(t *testing.T) {
		assert.Equal(t, 42, Must(42, nil))
	})

	t.Run("returns string value when err is nil", func(t *testing.T) {
		assert.Equal(t, "hello", Must("hello", nil))
	})

	t.Run("panics when err is non-nil", func(t *testing.T) {
		assert.Panics(t, func() { Must(0, errors.New("boom")) })
	})

	t.Run("panic value is the original error", func(t *testing.T) {
		sentinel := errors.New("sentinel")
		assert.PanicsWithValue(t, sentinel, func() { Must(0, sentinel) })
	})
}

func TestOK(t *testing.T) {
	t.Parallel()

	t.Run("does not panic when err is nil", func(t *testing.T) {
		assert.NotPanics(t, func() { OK(nil) })
	})

	t.Run("panics when err is non-nil", func(t *testing.T) {
		assert.Panics(t, func() { OK(errors.New("failure")) })
	})

	t.Run("panic value is the original error", func(t *testing.T) {
		sentinel := errors.New("sentinel")
		assert.PanicsWithValue(t, sentinel, func() { OK(sentinel) })
	})
}
