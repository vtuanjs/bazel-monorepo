package must_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/vtuanjsorg/monorepo/libs/go/must"
)

func TestMust(t *testing.T) {
	t.Parallel()

	t.Run("returns value when err is nil", func(t *testing.T) {
		assert.Equal(t, 42, must.Must(42, nil))
	})

	t.Run("returns string value when err is nil", func(t *testing.T) {
		assert.Equal(t, "hello", must.Must("hello", nil))
	})

	t.Run("panics when err is non-nil", func(t *testing.T) {
		assert.Panics(t, func() { must.Must(0, errors.New("boom")) })
	})

	t.Run("panic value is the original error", func(t *testing.T) {
		sentinel := errors.New("sentinel")
		assert.PanicsWithValue(t, sentinel, func() { must.Must(0, sentinel) })
	})
}

func TestOK(t *testing.T) {
	t.Parallel()

	t.Run("does not panic when err is nil", func(t *testing.T) {
		assert.NotPanics(t, func() { must.OK(nil) })
	})

	t.Run("panics when err is non-nil", func(t *testing.T) {
		assert.Panics(t, func() { must.OK(errors.New("failure")) })
	})

	t.Run("panic value is the original error", func(t *testing.T) {
		sentinel := errors.New("sentinel")
		assert.PanicsWithValue(t, sentinel, func() { must.OK(sentinel) })
	})
}
