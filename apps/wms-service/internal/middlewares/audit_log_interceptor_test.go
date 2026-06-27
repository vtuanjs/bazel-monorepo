package middleware

import (
	"testing"

	"github.com/stretchr/testify/assert"
	wmsv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/wms/v1"
)

func TestMarshalPayload(t *testing.T) {
	t.Parallel()

	t.Run("render proto as JSON", func(t *testing.T) {
		out := string(marshalPayload(&wmsv1.GetByIdRequest{Id: "abc"}))
		assert.Contains(t, out, `"id":"abc"`)
	})

	t.Run("return null for non-proto value", func(t *testing.T) {
		assert.Equal(t, "null", string(marshalPayload(nil)))
		assert.Equal(t, "null", string(marshalPayload("not a proto")))
	})
}

func TestRedact(t *testing.T) {
	t.Parallel()

	t.Run("redact nested and array values", func(t *testing.T) {
		payload := map[string]any{
			"username": "bob",
			"token":    "abc",
			"nested":   map[string]any{"password": "p"},
			"list":     []any{map[string]any{"secret": "s"}},
		}
		redact(payload)
		assert.Equal(t, "bob", payload["username"])
		assert.Equal(t, "[REDACTED]", payload["token"])
		assert.Equal(t, "[REDACTED]", payload["nested"].(map[string]any)["password"])
		assert.Equal(t, "[REDACTED]", payload["list"].([]any)[0].(map[string]any)["secret"])
	})
}
