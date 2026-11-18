package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestWarehouseZone_Update(t *testing.T) {
	t.Parallel()

	t.Run("return zone with fields and remark set when remark is not empty", func(t *testing.T) {
		wz := &WarehouseZone{Name: "old"}
		wz.Update(UpdateWarehouseZoneInput{Name: "new", Remark: "note", TotalRows: 1, TotalColumns: 2, TotalLevels: 3})
		assert.Equal(t, "new", wz.Name)
		assert.Equal(t, int32(1), wz.TotalRows)
		assert.Equal(t, int32(2), wz.TotalColumns)
		assert.Equal(t, int32(3), wz.TotalLevels)
		if assert.NotNil(t, wz.Remark) {
			assert.Equal(t, "note", *wz.Remark)
		}
		assert.Nil(t, wz.UpdatedByID)
	})

	t.Run("return zone with remark cleared when remark is empty", func(t *testing.T) {
		old := "old"
		wz := &WarehouseZone{Remark: &old}
		wz.Update(UpdateWarehouseZoneInput{Name: "new"})
		assert.Nil(t, wz.Remark)
	})
}

func TestWarehouseZone_SoftDelete(t *testing.T) {
	t.Parallel()

	t.Run("return zone marked deleted when soft deleted", func(t *testing.T) {
		wz := &WarehouseZone{}
		wz.SoftDelete()
		if assert.NotNil(t, wz.DeletedAt) {
			assert.WithinDuration(t, time.Now(), *wz.DeletedAt, time.Second)
		}
		assert.Nil(t, wz.UpdatedByID)
	})
}

func TestWarehouseZone_MarkUpdated(t *testing.T) {
	t.Parallel()

	t.Run("record actor and stamp updated_at in UTC without touching version", func(t *testing.T) {
		x := WarehouseZone{Version: 3}
		x.MarkUpdated("actor-1")
		if assert.NotNil(t, x.UpdatedByID) {
			assert.Equal(t, "actor-1", *x.UpdatedByID)
		}
		assert.WithinDuration(t, time.Now(), x.UpdatedAt, time.Second)
		assert.Equal(t, time.UTC, x.UpdatedAt.Location())
		assert.Equal(t, int32(3), x.Version)
	})
}
