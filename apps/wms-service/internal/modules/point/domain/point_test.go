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

		p.Update(UpdatePointInput{Name: "New", Latitude: &lat, Longitude: &lon, Address: &addr, Remark: &remark}, "actor-1")

		assert.Equal(t, "New", p.Name)
		assert.Equal(t, &lat, p.Latitude)
		assert.Equal(t, &lon, p.Longitude)
		assert.Equal(t, &addr, p.Address)
		assert.Equal(t, &remark, p.Remark)
		assert.Equal(t, "PT-1", p.Code)
		assert.Equal(t, "actor-1", *p.UpdatedByID)
	})
}

func TestPoint_SoftDelete(t *testing.T) {
	t.Parallel()

	t.Run("return point marked deleted when soft deleted", func(t *testing.T) {
		now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
		p := &Point{ID: "p-1"}

		p.SoftDelete("actor-1", now)

		assert.Equal(t, now, *p.DeletedAt)
		assert.Equal(t, "actor-1", *p.UpdatedByID)
	})
}
