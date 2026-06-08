package val_test

import (
	"testing"

	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func TestOr(t *testing.T) {
	t.Run("returns first non-zero string", func(t *testing.T) {
		if got := val.Or("", "b", "c"); got != "b" {
			t.Fatalf("got %q, want %q", got, "b")
		}
	})
	t.Run("returns zero when all zero", func(t *testing.T) {
		if got := val.Or("", ""); got != "" {
			t.Fatalf("got %q, want empty", got)
		}
	})
	t.Run("returns first non-zero int", func(t *testing.T) {
		if got := val.Or(0, 0, 42); got != 42 {
			t.Fatalf("got %d, want 42", got)
		}
	})
	t.Run("single non-zero value", func(t *testing.T) {
		if got := val.Or("only"); got != "only" {
			t.Fatalf("got %q, want %q", got, "only")
		}
	})
}

func TestPtrStr(t *testing.T) {
	t.Run("returns pointer for non-empty string", func(t *testing.T) {
		p := val.PtrStr("hello")
		if p == nil {
			t.Fatal("expected non-nil pointer")
		}
		if *p != "hello" {
			t.Fatalf("got %q, want %q", *p, "hello")
		}
	})
	t.Run("returns nil for empty string", func(t *testing.T) {
		if p := val.PtrStr(""); p != nil {
			t.Fatalf("expected nil, got %v", p)
		}
	})
}

func TestDerefStr(t *testing.T) {
	t.Run("returns value when pointer is non-nil", func(t *testing.T) {
		s := "world"
		if got := val.DerefStr(&s, "fallback"); got != "world" {
			t.Fatalf("got %q, want %q", got, "world")
		}
	})
	t.Run("returns fallback when pointer is nil", func(t *testing.T) {
		if got := val.DerefStr(nil, "fallback"); got != "fallback" {
			t.Fatalf("got %q, want %q", got, "fallback")
		}
	})
}

func TestPtrInt32(t *testing.T) {
	t.Run("returns pointer for non-zero", func(t *testing.T) {
		p := val.PtrInt32(42)
		if p == nil || *p != 42 {
			t.Fatalf("got %v, want 42", p)
		}
	})
	t.Run("returns nil for zero", func(t *testing.T) {
		if p := val.PtrInt32(0); p != nil {
			t.Fatalf("expected nil, got %v", p)
		}
	})
}

func TestDerefInt32(t *testing.T) {
	v := int32(7)
	if got := val.DerefInt32(&v, 99); got != 7 {
		t.Fatalf("got %d, want 7", got)
	}
	if got := val.DerefInt32(nil, 99); got != 99 {
		t.Fatalf("got %d, want 99", got)
	}
}

func TestPtrInt64(t *testing.T) {
	t.Run("returns pointer for non-zero", func(t *testing.T) {
		p := val.PtrInt64(100)
		if p == nil || *p != 100 {
			t.Fatalf("got %v, want 100", p)
		}
	})
	t.Run("returns nil for zero", func(t *testing.T) {
		if p := val.PtrInt64(0); p != nil {
			t.Fatalf("expected nil, got %v", p)
		}
	})
}

func TestDerefInt64(t *testing.T) {
	v := int64(55)
	if got := val.DerefInt64(&v, 0); got != 55 {
		t.Fatalf("got %d, want 55", got)
	}
	if got := val.DerefInt64(nil, 55); got != 55 {
		t.Fatalf("got %d, want 55", got)
	}
}

func TestPtrBool(t *testing.T) {
	t.Run("returns pointer for true", func(t *testing.T) {
		p := val.PtrBool(true)
		if p == nil || !*p {
			t.Fatalf("got %v, want true", p)
		}
	})
	t.Run("returns nil for false", func(t *testing.T) {
		if p := val.PtrBool(false); p != nil {
			t.Fatalf("expected nil, got %v", p)
		}
	})
}

func TestDerefBool(t *testing.T) {
	v := true
	if got := val.DerefBool(&v, false); !got {
		t.Fatal("got false, want true")
	}
	if got := val.DerefBool(nil, true); !got {
		t.Fatal("got false, want true (fallback)")
	}
}

func TestPtrFloat64(t *testing.T) {
	t.Run("returns pointer for non-zero", func(t *testing.T) {
		p := val.PtrFloat64(3.14)
		if p == nil || *p != 3.14 {
			t.Fatalf("got %v, want 3.14", p)
		}
	})
	t.Run("returns nil for zero", func(t *testing.T) {
		if p := val.PtrFloat64(0); p != nil {
			t.Fatalf("expected nil, got %v", p)
		}
	})
}

func TestDerefFloat64(t *testing.T) {
	v := 2.71
	if got := val.DerefFloat64(&v, 0); got != 2.71 {
		t.Fatalf("got %f, want 2.71", got)
	}
	if got := val.DerefFloat64(nil, 9.9); got != 9.9 {
		t.Fatalf("got %f, want 9.9", got)
	}
}
