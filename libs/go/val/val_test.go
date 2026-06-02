package val_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func TestOr(t *testing.T) {
	t.Parallel()

	t.Run("returns first non-zero int", func(t *testing.T) {
		assert.Equal(t, 3, val.Or(0, 0, 3, 5))
	})

	t.Run("returns zero when all args are zero", func(t *testing.T) {
		assert.Equal(t, 0, val.Or(0, 0, 0))
	})

	t.Run("returns first non-empty string", func(t *testing.T) {
		assert.Equal(t, "hello", val.Or("", "hello", "world"))
	})

	t.Run("returns zero with no args", func(t *testing.T) {
		assert.Equal(t, 0, val.Or[int]())
	})

	t.Run("returns single non-zero arg", func(t *testing.T) {
		assert.Equal(t, 7, val.Or(7))
	})
}

func TestPtr(t *testing.T) {
	t.Parallel()

	t.Run("returns non-nil pointer", func(t *testing.T) {
		assert.NotNil(t, val.Ptr(42))
	})

	t.Run("pointer holds correct value", func(t *testing.T) {
		assert.Equal(t, 42, *val.Ptr(42))
	})

	t.Run("pointer is independent of source variable", func(t *testing.T) {
		v := 42
		p := val.Ptr(v)
		v = 99
		assert.Equal(t, 42, *p)
	})

	t.Run("works with string", func(t *testing.T) {
		assert.Equal(t, "hello", *val.Ptr("hello"))
	})
}

func TestDeref(t *testing.T) {
	t.Parallel()

	t.Run("returns dereferenced value when not nil", func(t *testing.T) {
		v := 42
		assert.Equal(t, 42, val.Deref(&v, 0))
	})

	t.Run("returns fallback when pointer is nil", func(t *testing.T) {
		assert.Equal(t, 99, val.Deref((*int)(nil), 99))
	})

	t.Run("returns fallback string when nil", func(t *testing.T) {
		assert.Equal(t, "default", val.Deref((*string)(nil), "default"))
	})

	t.Run("returns zero fallback when nil and fallback is zero", func(t *testing.T) {
		assert.Equal(t, 0, val.Deref((*int)(nil), 0))
	})
}
