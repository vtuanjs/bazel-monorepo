package val

import (
	"encoding/json"
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
	"google.golang.org/protobuf/types/known/structpb"
)

// Or returns the first non-zero value from the provided arguments.
func Or[T comparable](vals ...T) T {
	var zero T
	for _, v := range vals {
		if v != zero {
			return v
		}
	}
	return zero
}

func PtrStr(v string) *string {
	if v == "" {
		return nil
	}
	return &v
}

func DerefStr(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

func PtrInt32(v int32) *int32 {
	if v == 0 {
		return nil
	}
	return &v
}

func DerefInt32(v *int32, fallback int32) int32 {
	if v == nil {
		return fallback
	}
	return *v
}

func PtrInt64(v int64) *int64 {
	if v == 0 {
		return nil
	}
	return &v
}

func DerefInt64(v *int64) int64 {
	if v == nil {
		return 0
	}
	return *v
}

func PtrBool(v bool) *bool {
	if !v {
		return nil
	}
	return &v
}

func DerefBool(v *bool) bool {
	if v == nil {
		return false
	}
	return *v
}

func PtrFloat64(v float64) *float64 {
	if v == 0 {
		return nil
	}
	return &v
}

func DerefFloat64(v *float64) float64 {
	if v == nil {
		return 0
	}
	return *v
}

func TimeStr(v *time.Time) string {
	if v == nil {
		return ""
	}
	return v.String()
}

// OrNewID returns id, or a fresh UUIDv7 when id is empty, so a record always has
// a primary key regardless of whether the caller supplied one.
func OrNewID(id string) string {
	if id == "" {
		return idutil.Uuidv7()
	}
	return id
}

// TimeOrNow returns t.UTC() when t is set, else the current UTC time, so a
// NOT NULL timestamp column always has a value.
func TimeOrNow(t time.Time) time.Time {
	if t.IsZero() {
		return time.Now().UTC()
	}
	return t.UTC()
}

// StructToJSON marshals a google.protobuf.Struct into the JSON it encodes. A nil
// Struct yields nil (so a jsonb column stays NULL rather than holding "null"),
// and a marshal failure also yields nil so callers on a best-effort path need
// not handle an error.
func StructToJSON(s *structpb.Struct) json.RawMessage {
	if s == nil {
		return nil
	}
	b, err := s.MarshalJSON()
	if err != nil {
		return nil
	}
	return b
}
