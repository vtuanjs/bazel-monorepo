package must_test

import (
	"errors"
	"testing"

	"github.com/vtuanjsorg/monorepo/libs/go/must"
)

func TestMust(t *testing.T) {
	t.Parallel()

	t.Run("returns value when err is nil", func(t *testing.T) {
		got := must.Must(42, nil)
		if got != 42 {
			t.Fatalf("expected 42, got %d", got)
		}
	})

	t.Run("returns string value when err is nil", func(t *testing.T) {
		got := must.Must("hello", nil)
		if got != "hello" {
			t.Fatalf("expected hello, got %s", got)
		}
	})

	t.Run("panics when err is non-nil", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Fatal("expected panic, got none")
			}
		}()
		must.Must(0, errors.New("boom"))
	})

	t.Run("panic value is the original error", func(t *testing.T) {
		sentinel := errors.New("sentinel")
		defer func() {
			r := recover()
			if r == nil {
				t.Fatal("expected panic")
			}
			if r != sentinel {
				t.Fatalf("expected panic value to be sentinel error, got %v", r)
			}
		}()
		must.Must(0, sentinel)
	})
}

func TestOK(t *testing.T) {
	t.Parallel()

	t.Run("does not panic when err is nil", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("unexpected panic: %v", r)
			}
		}()
		must.OK(nil)
	})

	t.Run("panics when err is non-nil", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Fatal("expected panic, got none")
			}
		}()
		must.OK(errors.New("failure"))
	})

	t.Run("panic value is the original error", func(t *testing.T) {
		sentinel := errors.New("sentinel")
		defer func() {
			r := recover()
			if r == nil {
				t.Fatal("expected panic")
			}
			if r != sentinel {
				t.Fatalf("expected panic value to be sentinel error, got %v", r)
			}
		}()
		must.OK(sentinel)
	})
}
