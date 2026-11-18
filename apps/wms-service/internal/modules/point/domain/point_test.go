package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestPoint_Update(t *testing.T) {
	t.Parallel()

	t.Run("return point with the editable fields replaced when updated", func(t *testing.T) {
		lat, lon := 10.5, 106.7
		addr, remark := "1 Le Loi", "gate B"
		p := &Point{ID: "p-1", OrgID: "org-1", Code: "PT-1", Name: "Old"}

		p.Update(UpdatePointInput{Name: "New", Latitude: &lat, Longitude: &lon, Address: &addr, Remark: &remark})

		assert.Equal(t, "New", p.Name)
		assert.Equal(t, &lat, p.Latitude)
		assert.Equal(t, &lon, p.Longitude)
		assert.Equal(t, &addr, p.Address)
		assert.Equal(t, &remark, p.Remark)
		assert.Equal(t, "PT-1", p.Code)
		assert.Nil(t, p.UpdatedByID)
	})
}

func TestPoint_SoftDelete(t *testing.T) {
	t.Parallel()

	t.Run("return point marked deleted when soft deleted", func(t *testing.T) {
		p := &Point{ID: "p-1"}

		p.SoftDelete()

		assert.WithinDuration(t, time.Now(), *p.DeletedAt, time.Second)
		assert.Nil(t, p.UpdatedByID)
	})
}

func TestPoint_MarkUpdated(t *testing.T) {
	t.Parallel()

	t.Run("record actor and stamp updated_at in UTC without touching version", func(t *testing.T) {
		x := Point{Version: 3}
		x.MarkUpdated("actor-1")
		if assert.NotNil(t, x.UpdatedByID) {
			assert.Equal(t, "actor-1", *x.UpdatedByID)
		}
		assert.WithinDuration(t, time.Now(), x.UpdatedAt, time.Second)
		assert.Equal(t, time.UTC, x.UpdatedAt.Location())
		assert.Equal(t, int32(3), x.Version)
	})
}
