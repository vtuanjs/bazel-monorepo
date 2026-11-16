package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestWarehouseLocation_Update(t *testing.T) {
	t.Parallel()

	t.Run("return location with fields and remark set when remark is not empty", func(t *testing.T) {
		wl := &WarehouseLocation{Name: "old"}
		wl.Update(UpdateWarehouseLocationInput{Name: "new", Remark: "note", RowNo: 1, ColumnNo: 2, LevelNo: 3}, "actor-1")
		assert.Equal(t, "new", wl.Name)
		assert.Equal(t, int32(1), wl.RowNo)
		assert.Equal(t, int32(2), wl.ColumnNo)
		assert.Equal(t, int32(3), wl.LevelNo)
		if assert.NotNil(t, wl.Remark) {
			assert.Equal(t, "note", *wl.Remark)
		}
		if assert.NotNil(t, wl.UpdatedByID) {
			assert.Equal(t, "actor-1", *wl.UpdatedByID)
		}
	})

	t.Run("return location with remark cleared when remark is empty", func(t *testing.T) {
		old := "old"
		wl := &WarehouseLocation{Remark: &old}
		wl.Update(UpdateWarehouseLocationInput{Name: "new"}, "actor-1")
		assert.Nil(t, wl.Remark)
	})
}

func TestWarehouseLocation_SoftDelete(t *testing.T) {
	t.Parallel()

	t.Run("return location marked deleted when soft deleted", func(t *testing.T) {
		now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
		wl := &WarehouseLocation{}
		wl.SoftDelete("actor-1", now)
		if assert.NotNil(t, wl.DeletedAt) {
			assert.Equal(t, now, *wl.DeletedAt)
		}
		if assert.NotNil(t, wl.UpdatedByID) {
			assert.Equal(t, "actor-1", *wl.UpdatedByID)
		}
	})
}
