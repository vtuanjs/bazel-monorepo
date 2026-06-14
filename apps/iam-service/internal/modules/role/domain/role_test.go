package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNew(t *testing.T) {
	t.Parallel()

	t.Run("return role with generated ID and provided fields", func(t *testing.T) {
		role := New("Admin", "SYSTEM", "System administrator", 1)
		assert.NotEmpty(t, role.ID)
		assert.Equal(t, "Admin", role.Name)
		assert.Equal(t, "SYSTEM", role.Group)
		assert.Equal(t, "System administrator", role.Description)
		assert.Nil(t, role.DeletedAt)
	})
}

func TestToOutput(t *testing.T) {
	t.Parallel()

	t.Run("return role output with all fields mapped", func(t *testing.T) {
		role := New("Editor", "CONTENT", "Content editor", 1)
		out := ToOutput(&role)
		assert.Equal(t, role.ID, out.ID)
		assert.Equal(t, "Editor", out.Name)
		assert.Equal(t, "CONTENT", out.Group)
		assert.Equal(t, "Content editor", out.Description)
		assert.Equal(t, role.CreatedAt, out.CreatedAt)
	})
}
