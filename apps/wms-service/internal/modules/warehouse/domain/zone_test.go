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
		wz.Update(UpdateWarehouseZoneInput{Name: "new", Remark: "note", TotalRows: 1, TotalColumns: 2, TotalLevels: 3}, "actor-1")
		assert.Equal(t, "new", wz.Name)
		assert.Equal(t, int32(1), wz.TotalRows)
		assert.Equal(t, int32(2), wz.TotalColumns)
		assert.Equal(t, int32(3), wz.TotalLevels)
		if assert.NotNil(t, wz.Remark) {
			assert.Equal(t, "note", *wz.Remark)
		}
		if assert.NotNil(t, wz.UpdatedByID) {
			assert.Equal(t, "actor-1", *wz.UpdatedByID)
		}
	})

	t.Run("return zone with remark cleared when remark is empty", func(t *testing.T) {
		old := "old"
		wz := &WarehouseZone{Remark: &old}
		wz.Update(UpdateWarehouseZoneInput{Name: "new"}, "actor-1")
		assert.Nil(t, wz.Remark)
	})
}

func TestWarehouseZone_SoftDelete(t *testing.T) {
	t.Parallel()

	t.Run("return zone marked deleted when soft deleted", func(t *testing.T) {
		now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
		wz := &WarehouseZone{}
		wz.SoftDelete("actor-1", now)
		if assert.NotNil(t, wz.DeletedAt) {
			assert.Equal(t, now, *wz.DeletedAt)
		}
		if assert.NotNil(t, wz.UpdatedByID) {
			assert.Equal(t, "actor-1", *wz.UpdatedByID)
		}
	})
}
