package middleware

import (
	"testing"

	"github.com/stretchr/testify/assert"
	iamv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/iam/v1"
)

func TestMarshalPayload(t *testing.T) {
	t.Parallel()

	t.Run("redact sensitive fields", func(t *testing.T) {
		out := string(marshalPayload(&iamv1.LoginRequest{Username: "alice", Password: "hunter2"}))
		assert.Contains(t, out, `"username":"alice"`)
		assert.Contains(t, out, `"password":"[REDACTED]"`)
		assert.NotContains(t, out, "hunter2")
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
