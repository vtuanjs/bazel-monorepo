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
		role.Update(UpdateInput{ID: "r1", Name: "New", Description: "new"})
		assert.Equal(t, "New", role.Name)
		assert.Equal(t, "new", role.Description)
		assert.Equal(t, "SYSTEM", role.AppID)
		assert.Equal(t, "creator", role.CreatedByID)
		assert.Empty(t, role.UpdatedByID)
	})
}

func TestRole_SoftDelete(t *testing.T) {
	t.Parallel()

	t.Run("return role marked deleted at now", func(t *testing.T) {
		role := Role{ID: "r1"}
		role.SoftDelete()
		if assert.NotNil(t, role.DeletedAt) {
			assert.WithinDuration(t, time.Now(), *role.DeletedAt, time.Second)
		}
		assert.Empty(t, role.UpdatedByID)
	})
}

func TestRole_MarkUpdated(t *testing.T) {
	t.Parallel()

	t.Run("record actor and stamp updated_at in UTC without touching version", func(t *testing.T) {
		x := Role{Version: 3}
		x.MarkUpdated("actor-1")
		assert.Equal(t, "actor-1", x.UpdatedByID)
		assert.WithinDuration(t, time.Now(), x.UpdatedAt, time.Second)
		assert.Equal(t, time.UTC, x.UpdatedAt.Location())
		assert.Equal(t, int32(3), x.Version)
	})
}
