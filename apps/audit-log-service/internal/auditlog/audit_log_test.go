package auditlog

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	auditv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/audit/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestFromProto(t *testing.T) {
	reqAt := time.Date(2026, 6, 27, 10, 0, 0, 0, time.UTC)

	p := &auditv1.AuditLog{
		Id:          "p-1",
		TraceId:     "trace-9",
		Url:         "/x",
		Header:      `{"h":"1"}`,
		Request:     `{"r":"2"}`,
		Response:    `{"s":"3"}`,
		Status:      "OK",
		RequestedAt: timestamppb.New(reqAt),
		Duration:    12,
		OrgId:       "org-9",
		UserId:      "user-9",
		Source:      "wms",
	}

	got := fromProto(p)

	assert.Equal(t, "p-1", got.ID)
	assert.Equal(t, json.RawMessage(`{"h":"1"}`), got.Header)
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
