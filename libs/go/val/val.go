package val

import (
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"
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

func DerefStr(v *string, fallback string) string {
	if v == nil {
		return fallback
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

func DerefInt64(v *int64, fallback int64) int64 {
	if v == nil {
		return fallback
	}
	return *v
}

func PtrBool(v bool) *bool {
	if !v {
		return nil
	}
	return &v
}

func DerefBool(v *bool, fallback bool) bool {
	if v == nil {
		return fallback
	}
	return *v
}

func PtrFloat64(v float64) *float64 {
	if v == 0 {
		return nil
	}
	return &v
}

func DerefFloat64(v *float64, fallback float64) float64 {
	if v == nil {
		return fallback
	}
	return *v
}

func TimeStr(v *time.Time) string {
	if v == nil {
		return ""
	}
	return v.String()
}

func TimeProto(v *time.Time) *timestamppb.Timestamp {
	if v == nil {
		return nil
	}
	return timestamppb.New(*v)
}
