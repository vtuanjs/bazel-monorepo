package val_test

import (
	"testing"

	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func TestOr(t *testing.T) {
	t.Parallel()

	t.Run("returns first non-zero int", func(t *testing.T) {
		if got := val.Or(0, 0, 3, 5); got != 3 {
			t.Fatalf("expected 3, got %d", got)
		}
	})

	t.Run("returns zero when all args are zero", func(t *testing.T) {
		if got := val.Or(0, 0, 0); got != 0 {
			t.Fatalf("expected 0, got %d", got)
		}
	})

	t.Run("returns first non-empty string", func(t *testing.T) {
		if got := val.Or("", "hello", "world"); got != "hello" {
			t.Fatalf("expected hello, got %s", got)
		}
	})

	t.Run("returns zero with no args", func(t *testing.T) {
		if got := val.Or[int](); got != 0 {
			t.Fatalf("expected 0, got %d", got)
		}
	})

	t.Run("returns single non-zero arg", func(t *testing.T) {
		if got := val.Or(7); got != 7 {
			t.Fatalf("expected 7, got %d", got)
		}
	})
}

func TestPtr(t *testing.T) {
	t.Parallel()

	t.Run("returns non-nil pointer", func(t *testing.T) {
		p := val.Ptr(42)
		if p == nil {
			t.Fatal("expected non-nil pointer")
		}
	})

	t.Run("pointer holds correct value", func(t *testing.T) {
		p := val.Ptr(42)
		if *p != 42 {
			t.Fatalf("expected *p=42, got %d", *p)
		}
	})

	t.Run("pointer is independent of source variable", func(t *testing.T) {
		v := 42
		p := val.Ptr(v)
		v = 99
		if *p != 42 {
			t.Fatalf("expected *p=42 after mutating v, got %d", *p)
		}
	})

	t.Run("works with string", func(t *testing.T) {
		p := val.Ptr("hello")
		if *p != "hello" {
			t.Fatalf("expected hello, got %s", *p)
		}
	})
}

func TestDeref(t *testing.T) {
	t.Parallel()

	t.Run("returns dereferenced value when not nil", func(t *testing.T) {
		v := 42
		if got := val.Deref(&v, 0); got != 42 {
			t.Fatalf("expected 42, got %d", got)
		}
	})

	t.Run("returns fallback when pointer is nil", func(t *testing.T) {
		if got := val.Deref((*int)(nil), 99); got != 99 {
			t.Fatalf("expected 99, got %d", got)
		}
	})

	t.Run("returns fallback string when nil", func(t *testing.T) {
		if got := val.Deref((*string)(nil), "default"); got != "default" {
			t.Fatalf("expected default, got %s", got)
		}
	})

	t.Run("returns zero fallback when nil and fallback is zero", func(t *testing.T) {
		if got := val.Deref((*int)(nil), 0); got != 0 {
			t.Fatalf("expected 0, got %d", got)
		}
	})
}
