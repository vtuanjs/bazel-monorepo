package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNew(t *testing.T) {
	t.Parallel()

	t.Run("return user with generated ID and not activated", func(t *testing.T) {
		u := New("alice@example.com", "hashed-pass", "Alice", "Alice", "Smith")
		assert.NotEmpty(t, u.ID)
		assert.Equal(t, "alice@example.com", u.Email)
		assert.Equal(t, "hashed-pass", u.Password)
		assert.Equal(t, "Alice", u.Name)
		assert.False(t, u.Activated)
		assert.True(t, u.ChangePassRequired)
	})
}

func TestUser_IsActive(t *testing.T) {
	t.Parallel()

	t.Run("return true when activated and not locked and not deleted", func(t *testing.T) {
		u := &User{Activated: true, Locked: false}
		assert.True(t, u.IsActive())
	})

	t.Run("return false when not activated", func(t *testing.T) {
		u := &User{Activated: false, Locked: false}
		assert.False(t, u.IsActive())
	})

	t.Run("return false when locked", func(t *testing.T) {
		u := &User{Activated: true, Locked: true}
		assert.False(t, u.IsActive())
	})

	t.Run("return false when deleted", func(t *testing.T) {
		now := time.Now()
		u := &User{Activated: true, Locked: false, DeletedAt: &now}
		assert.False(t, u.IsActive())
	})
}

func TestToOutput(t *testing.T) {
	t.Parallel()

	t.Run("map all user fields to output", func(t *testing.T) {
		role := RoleInternalAdmin
		u := &User{
			ID: "u1", Email: "bob@example.com", Role: role,
			Name: "Bob", Activated: true, Locked: false,
		}
		out := ToOutput(u)
		assert.Equal(t, "u1", out.ID)
		assert.Equal(t, "bob@example.com", out.Email)
		assert.Equal(t, role, out.Role)
		assert.Equal(t, "Bob", out.Name)
		assert.True(t, out.Activated)
		assert.False(t, out.Locked)
	})
}
