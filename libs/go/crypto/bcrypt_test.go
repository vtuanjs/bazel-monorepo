package crypto_test

import (
	"testing"

	"github.com/vtuanjsorg/monorepo/libs/go/crypto"
)

func TestHash(t *testing.T) {
	t.Parallel()

	t.Run("returns non-empty hash", func(t *testing.T) {
		hash, err := crypto.Hash("password123")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if hash == "" {
			t.Fatal("expected non-empty hash")
		}
	})

	t.Run("same input produces different hashes", func(t *testing.T) {
		h1, _ := crypto.Hash("password")
		h2, _ := crypto.Hash("password")
		if h1 == h2 {
			t.Fatal("expected bcrypt to produce different hashes for same input")
		}
	})

	t.Run("empty password hashes successfully", func(t *testing.T) {
		hash, err := crypto.Hash("")
		if err != nil {
			t.Fatalf("unexpected error hashing empty string: %v", err)
		}
		if hash == "" {
			t.Fatal("expected non-empty hash")
		}
	})
}

func TestVerify(t *testing.T) {
	t.Parallel()

	t.Run("returns nil for correct password", func(t *testing.T) {
		hash, _ := crypto.Hash("secret")
		if err := crypto.Verify("secret", hash); err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}
	})

	t.Run("returns error for wrong password", func(t *testing.T) {
		hash, _ := crypto.Hash("secret")
		if err := crypto.Verify("wrong", hash); err == nil {
			t.Fatal("expected error for wrong password, got nil")
		}
	})

	t.Run("returns error for invalid hash", func(t *testing.T) {
		if err := crypto.Verify("password", "not-a-valid-hash"); err == nil {
			t.Fatal("expected error for invalid hash, got nil")
		}
	})

	t.Run("round-trip hash and verify", func(t *testing.T) {
		plain := "my-secure-password"
		hash, err := crypto.Hash(plain)
		if err != nil {
			t.Fatalf("Hash failed: %v", err)
		}
		if err := crypto.Verify(plain, hash); err != nil {
			t.Fatalf("Verify failed after Hash: %v", err)
		}
	})
}
