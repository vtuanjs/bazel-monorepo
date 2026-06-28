package auditlog

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	auditevent "github.com/vtuanjsorg/monorepo/libs/go/events/auditlog"
	auditv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/audit/v1"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// mustStruct builds a google.protobuf.Struct from a JSON object literal, failing
// the test if it doesn't parse.
func mustStruct(t *testing.T, jsonObj string) *structpb.Struct {
	t.Helper()
	var m map[string]any
	require.NoError(t, json.Unmarshal([]byte(jsonObj), &m))
	s, err := structpb.NewStruct(m)
	require.NoError(t, err)
	return s
}

func TestFromEvent(t *testing.T) {
	reqAt := time.Date(2026, 6, 27, 10, 0, 0, 0, time.UTC)

	e := auditevent.AuditLog{
		ID:          "e-1",
		TraceID:     "trace-9",
		URL:         "/x",
		Header:      json.RawMessage(`{"h":"1"}`),
		Request:     json.RawMessage(`{"r":"2"}`),
		Response:    json.RawMessage(`{"s":"3"}`),
		Status:      "OK",
		RequestedAt: reqAt,
		Duration:    12,
		OrgID:       "org-9",
		UserID:      "user-9",
		Source:      "wms",
	}

	got := fromEvent(e)

	assert.Equal(t, "e-1", got.ID)
	assert.JSONEq(t, `{"h":"1"}`, string(got.Header))
	assert.Equal(t, reqAt, got.RequestedAt)
	require.NotNil(t, got.UserID)
	assert.Equal(t, "user-9", *got.UserID)
	assert.Equal(t, "wms", got.Source)
}

func TestFromEvent_EmptyUserIDIsNil(t *testing.T) {
	got := fromEvent(auditevent.AuditLog{ID: "e-2"})
	assert.Nil(t, got.UserID)
	// requested_at/responded_at fall back to now so the NOT NULL columns are set.
	assert.False(t, got.RequestedAt.IsZero())
	assert.False(t, got.RespondedAt.IsZero())
}

func TestFromProto(t *testing.T) {
	reqAt := time.Date(2026, 6, 27, 10, 0, 0, 0, time.UTC)

	p := &auditv1.AuditLog{
		Id:          "p-1",
		TraceId:     "trace-9",
		Url:         "/x",
		Header:      mustStruct(t, `{"h":"1"}`),
		Request:     mustStruct(t, `{"r":"2"}`),
		Response:    mustStruct(t, `{"s":"3"}`),
		Status:      "OK",
		RequestedAt: timestamppb.New(reqAt),
		Duration:    12,
		OrgId:       "org-9",
		UserId:      "user-9",
		Source:      "wms",
	}

	got := fromProto(p)

	assert.Equal(t, "p-1", got.ID)
	assert.JSONEq(t, `{"h":"1"}`, string(got.Header))
	assert.Equal(t, reqAt, got.RequestedAt)
	require.NotNil(t, got.UserID)
	assert.Equal(t, "user-9", *got.UserID)
	assert.Equal(t, "wms", got.Source)
}

func TestFromProto_EmptyUserIDIsNil(t *testing.T) {
	got := fromProto(&auditv1.AuditLog{Id: "p-2"})
	assert.Nil(t, got.UserID)
	// requested_at/responded_at fall back to now so the NOT NULL columns are set.
	assert.False(t, got.RequestedAt.IsZero())
	assert.False(t, got.RespondedAt.IsZero())
}

func TestFromProto_GeneratesIDWhenEmpty(t *testing.T) {
	got := fromProto(&auditv1.AuditLog{})
	assert.NotEmpty(t, got.ID, "a missing id should be backfilled with a UUID")
}
