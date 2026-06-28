package val_test

import (
	"testing"
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/val"
	"google.golang.org/protobuf/types/known/structpb"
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
		if got := val.DerefStr(&s); got != "world" {
			t.Fatalf("got %q, want %q", got, "world")
		}
	})
	t.Run("returns empty string when pointer is nil", func(t *testing.T) {
		if got := val.DerefStr(nil); got != "" {
			t.Fatalf("got %q, want %q", got, "")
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
	if got := val.DerefInt64(&v); got != 55 {
		t.Fatalf("got %d, want 55", got)
	}
	if got := val.DerefInt64(nil); got != 0 {
		t.Fatalf("got %d, want 0", got)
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
	if got := val.DerefBool(&v); !got {
		t.Fatal("got false, want true")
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
	if got := val.DerefFloat64(&v); got != 2.71 {
		t.Fatalf("got %f, want 2.71", got)
	}
	if got := val.DerefFloat64(nil); got != 0 {
		t.Fatalf("got %f, want 0", got)
	}
}

func TestOrNewID(t *testing.T) {
	t.Run("keeps the supplied id", func(t *testing.T) {
		if got := val.OrNewID("given"); got != "given" {
			t.Fatalf("got %q, want %q", got, "given")
		}
	})
	t.Run("generates an id when empty", func(t *testing.T) {
		if got := val.OrNewID(""); got == "" {
			t.Fatal("expected a generated id, got empty")
		}
	})
}

func TestTimeOrNow(t *testing.T) {
	t.Run("returns t in UTC when set", func(t *testing.T) {
		in := time.Date(2026, 6, 28, 10, 0, 0, 0, time.UTC)
		if got := val.TimeOrNow(in); !got.Equal(in) {
			t.Fatalf("got %v, want %v", got, in)
		}
	})
	t.Run("returns now when not set", func(t *testing.T) {
		if got := val.TimeOrNow(time.Time{}); got.IsZero() {
			t.Fatal("expected current time, got zero")
		}
	})
}

func TestStructToJSON(t *testing.T) {
	t.Run("marshals struct to JSON", func(t *testing.T) {
		s, err := structpb.NewStruct(map[string]any{"a": float64(1)})
		if err != nil {
			t.Fatalf("NewStruct: %v", err)
		}
		if got := string(val.StructToJSON(s)); got != `{"a":1}` {
			t.Fatalf("got %q, want %q", got, `{"a":1}`)
		}
	})
	t.Run("returns nil for nil struct", func(t *testing.T) {
		if got := val.StructToJSON(nil); got != nil {
			t.Fatalf("expected nil, got %q", string(got))
		}
	})
}
