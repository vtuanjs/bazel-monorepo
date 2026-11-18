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
		wl.Update(UpdateWarehouseLocationInput{Name: "new", Remark: "note", RowNo: 1, ColumnNo: 2, LevelNo: 3})
		assert.Equal(t, "new", wl.Name)
		assert.Equal(t, int32(1), wl.RowNo)
		assert.Equal(t, int32(2), wl.ColumnNo)
		assert.Equal(t, int32(3), wl.LevelNo)
		if assert.NotNil(t, wl.Remark) {
			assert.Equal(t, "note", *wl.Remark)
		}
		assert.Nil(t, wl.UpdatedByID)
	})

	t.Run("return location with remark cleared when remark is empty", func(t *testing.T) {
		old := "old"
		wl := &WarehouseLocation{Remark: &old}
		wl.Update(UpdateWarehouseLocationInput{Name: "new"})
		assert.Nil(t, wl.Remark)
	})
}

func TestWarehouseLocation_SoftDelete(t *testing.T) {
	t.Parallel()

	t.Run("return location marked deleted when soft deleted", func(t *testing.T) {
		wl := &WarehouseLocation{}
		wl.SoftDelete()
		if assert.NotNil(t, wl.DeletedAt) {
			assert.WithinDuration(t, time.Now(), *wl.DeletedAt, time.Second)
		}
		assert.Nil(t, wl.UpdatedByID)
	})
}

func TestWarehouseLocation_MarkUpdated(t *testing.T) {
	t.Parallel()

	t.Run("record actor and stamp updated_at in UTC without touching version", func(t *testing.T) {
		x := WarehouseLocation{Version: 3}
		x.MarkUpdated("actor-1")
		if assert.NotNil(t, x.UpdatedByID) {
			assert.Equal(t, "actor-1", *x.UpdatedByID)
		}
		assert.WithinDuration(t, time.Now(), x.UpdatedAt, time.Second)
		assert.Equal(t, time.UTC, x.UpdatedAt.Location())
		assert.Equal(t, int32(3), x.Version)
	})
}
