package val

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOr(t *testing.T) {
	t.Parallel()

	t.Run("returns first non-zero int", func(t *testing.T) {
		assert.Equal(t, 3, Or(0, 0, 3, 5))
	})

	t.Run("returns zero when all args are zero", func(t *testing.T) {
		assert.Equal(t, 0, Or(0, 0, 0))
	})

	t.Run("returns first non-empty string", func(t *testing.T) {
		assert.Equal(t, "hello", Or("", "hello", "world"))
	})

	t.Run("returns zero with no args", func(t *testing.T) {
		assert.Equal(t, 0, Or[int]())
	})

	t.Run("returns single non-zero arg", func(t *testing.T) {
		assert.Equal(t, 7, Or(7))
	})
}

func TestPtr(t *testing.T) {
	t.Parallel()

	t.Run("returns non-nil pointer", func(t *testing.T) {
		assert.NotNil(t, Ptr(42))
	})

	t.Run("pointer holds correct value", func(t *testing.T) {
		assert.Equal(t, 42, *Ptr(42))
	})

	t.Run("pointer is independent of source variable", func(t *testing.T) {
		v := 42
		p := Ptr(v)
		v = 99
		assert.Equal(t, 42, *p)
	})

	t.Run("works with string", func(t *testing.T) {
		assert.Equal(t, "hello", *Ptr("hello"))
	})
}

func TestDeref(t *testing.T) {
	t.Parallel()

	t.Run("returns dereferenced value when not nil", func(t *testing.T) {
		v := 42
		assert.Equal(t, 42, Deref(&v, 0))
	})

	t.Run("returns fallback when pointer is nil", func(t *testing.T) {
		assert.Equal(t, 99, Deref((*int)(nil), 99))
	})

	t.Run("returns fallback string when nil", func(t *testing.T) {
		assert.Equal(t, "default", Deref((*string)(nil), "default"))
	})

	t.Run("returns zero fallback when nil and fallback is zero", func(t *testing.T) {
		assert.Equal(t, 0, Deref((*int)(nil), 0))
	})
}
