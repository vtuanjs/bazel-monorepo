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
		pg.Update(UpdateProductGroupInput{Name: "new", Remark: "note"}, "actor-1")
		assert.Equal(t, "new", pg.Name)
		if assert.NotNil(t, pg.Remark) {
			assert.Equal(t, "note", *pg.Remark)
		}
		assert.Equal(t, "actor-1", pg.UpdatedByID)
	})

	t.Run("return group with remark cleared when remark is empty", func(t *testing.T) {
		old := "old"
		pg := &ProductGroup{Name: "old", Remark: &old}
		pg.Update(UpdateProductGroupInput{Name: "new"}, "actor-1")
		assert.Nil(t, pg.Remark)
		assert.Equal(t, "actor-1", pg.UpdatedByID)
	})
}

func TestProductGroup_SoftDelete(t *testing.T) {
	t.Parallel()

	t.Run("return group marked deleted when soft deleted", func(t *testing.T) {
		now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
		pg := &ProductGroup{}
		pg.SoftDelete("actor-1", now)
		if assert.NotNil(t, pg.DeletedAt) {
			assert.Equal(t, now, *pg.DeletedAt)
		}
		assert.Equal(t, "actor-1", pg.UpdatedByID)
	})
}
