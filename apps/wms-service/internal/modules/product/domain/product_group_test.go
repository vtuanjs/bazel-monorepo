package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestProductGroup_Update(t *testing.T) {
	t.Parallel()

	t.Run("return group with name and remark set when remark is not empty", func(t *testing.T) {
		pg := &ProductGroup{Name: "old", UpdatedByID: "u0"}
		pg.Update(UpdateProductGroupInput{Name: "new", Remark: "note"})
		assert.Equal(t, "new", pg.Name)
		if assert.NotNil(t, pg.Remark) {
			assert.Equal(t, "note", *pg.Remark)
		}
		assert.Equal(t, "u0", pg.UpdatedByID) // audit fields are MarkUpdated's job
	})

	t.Run("return group with remark cleared when remark is empty", func(t *testing.T) {
		old := "old"
		pg := &ProductGroup{Name: "old", Remark: &old}
		pg.Update(UpdateProductGroupInput{Name: "new"})
		assert.Nil(t, pg.Remark)
		assert.Empty(t, pg.UpdatedByID)
	})
}

func TestProductGroup_SoftDelete(t *testing.T) {
	t.Parallel()

	t.Run("return group marked deleted when soft deleted", func(t *testing.T) {
		pg := &ProductGroup{}
		pg.SoftDelete()
		if assert.NotNil(t, pg.DeletedAt) {
			assert.WithinDuration(t, time.Now(), *pg.DeletedAt, time.Second)
		}
		assert.Empty(t, pg.UpdatedByID)
	})
}

func TestProductGroup_MarkUpdated(t *testing.T) {
	t.Parallel()

	t.Run("record actor and stamp updated_at in UTC without touching version", func(t *testing.T) {
		x := ProductGroup{Version: 3}
		x.MarkUpdated("actor-1")
		assert.Equal(t, "actor-1", x.UpdatedByID)
		assert.WithinDuration(t, time.Now(), x.UpdatedAt, time.Second)
		assert.Equal(t, time.UTC, x.UpdatedAt.Location())
		assert.Equal(t, int32(3), x.Version)
	})
}
