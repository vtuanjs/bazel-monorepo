package api

import (
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

func NulableTimeToProto(v *time.Time) *timestamppb.Timestamp {
	if v == nil {
		return nil
	}
	if v.IsZero() {
		return nil
	}
	return timestamppb.New(*v)
}

func StringValueToPtr(v *wrapperspb.StringValue) *string {
	if v == nil {
		return nil
	}
	s := v.GetValue()
	if s == "" {
		return nil
	}
	return &s
}

func BoolValueToPtr(v *wrapperspb.BoolValue) *bool {
	if v == nil {
		return nil
	}
	b := v.GetValue()
	return &b
}

func Int32ValueToPtr(v *wrapperspb.Int32Value) *int32 {
	if v == nil {
		return nil
	}
	i := v.GetValue()
	if i == 0 {
		return nil
	}
	return &i
}

func Int64ValueToPtr(v *wrapperspb.Int64Value) *int64 {
	if v == nil {
		return nil
	}
	i := v.GetValue()
	if i == 0 {
		return nil
	}
	return &i
}
