package crypto

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHash(t *testing.T) {
	t.Parallel()

	t.Run("returns non-empty hash", func(t *testing.T) {
		hash, err := Hash("password123")
		assert.NoError(t, err)
		assert.NotEmpty(t, hash)
	})

	t.Run("same input produces different hashes", func(t *testing.T) {
		h1, _ := Hash("password")
		h2, _ := Hash("password")
		assert.NotEqual(t, h1, h2)
	})

	t.Run("empty password hashes successfully", func(t *testing.T) {
		hash, err := Hash("")
		assert.NoError(t, err)
		assert.NotEmpty(t, hash)
	})
}

func TestVerify(t *testing.T) {
	t.Parallel()

	t.Run("returns nil for correct password", func(t *testing.T) {
		hash, _ := Hash("secret")
		assert.NoError(t, Verify("secret", hash))
	})

	t.Run("returns error for wrong password", func(t *testing.T) {
		hash, _ := Hash("secret")
		assert.Error(t, Verify("wrong", hash))
	})

	t.Run("returns error for invalid hash", func(t *testing.T) {
		assert.Error(t, Verify("password", "not-a-valid-hash"))
	})

	t.Run("round-trip hash and verify", func(t *testing.T) {
		plain := "my-secure-password"
		hash, err := Hash(plain)
		assert.NoError(t, err)
		assert.NoError(t, Verify(plain, hash))
	})
}
