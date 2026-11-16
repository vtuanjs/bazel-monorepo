package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNew(t *testing.T) {
	t.Parallel()

	t.Run("return role with generated ID and provided fields", func(t *testing.T) {
		role := New("Admin", "SYSTEM", "System administrator")
		assert.NotEmpty(t, role.ID)
		assert.Equal(t, "Admin", role.Name)
		assert.Equal(t, "SYSTEM", role.AppID)
		assert.Equal(t, "System administrator", role.Description)
		assert.Nil(t, role.DeletedAt)
	})
}

func TestToOutput(t *testing.T) {
	t.Parallel()

	t.Run("return role output with all fields mapped", func(t *testing.T) {
		role := New("Editor", "CONTENT", "Content editor")
		out := ToOutput(&role)
		assert.Equal(t, role.ID, out.ID)
		assert.Equal(t, "Editor", out.Name)
		assert.Equal(t, "CONTENT", out.AppID)
		assert.Equal(t, "Content editor", out.Description)
		assert.Equal(t, role.CreatedAt, out.CreatedAt)
	})
}

func TestCreate(t *testing.T) {
	t.Parallel()

	t.Run("return role with input fields and actor as creator and updater", func(t *testing.T) {
		role := Create(CreateInput{Name: "Admin", AppID: "SYSTEM", Description: "desc"}, "actor-1")
		assert.NotEmpty(t, role.ID)
		assert.Equal(t, "Admin", role.Name)
		assert.Equal(t, "SYSTEM", role.AppID)
		assert.Equal(t, "desc", role.Description)
		assert.Equal(t, "actor-1", role.CreatedByID)
		assert.Equal(t, "actor-1", role.UpdatedByID)
	})
}

func TestRole_Update(t *testing.T) {
	t.Parallel()

	t.Run("return role with new name and description when updated", func(t *testing.T) {
		role := Role{ID: "r1", Name: "Old", AppID: "SYSTEM", Description: "old", CreatedByID: "creator"}
		role.Update(UpdateInput{ID: "r1", Name: "New", Description: "new"}, "actor-1")
		assert.Equal(t, "New", role.Name)
		assert.Equal(t, "new", role.Description)
		assert.Equal(t, "SYSTEM", role.AppID)
		assert.Equal(t, "creator", role.CreatedByID)
		assert.Equal(t, "actor-1", role.UpdatedByID)
	})
}

func TestRole_SoftDelete(t *testing.T) {
	t.Parallel()

	t.Run("return role marked deleted at now by actor", func(t *testing.T) {
		now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
		role := Role{ID: "r1"}
		role.SoftDelete("actor-1", now)
		if assert.NotNil(t, role.DeletedAt) {
			assert.Equal(t, now, *role.DeletedAt)
		}
		assert.Equal(t, "actor-1", role.UpdatedByID)
	})
}
