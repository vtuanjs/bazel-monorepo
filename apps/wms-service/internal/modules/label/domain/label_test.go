package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestLabel_Update(t *testing.T) {
	t.Parallel()

	t.Run("return label with the editable fields replaced when updated", func(t *testing.T) {
		color, remark := "#ff0000", "fragile"
		l := &Label{ID: "l-1", Code: "LBL-1", Name: "Old"}

		l.Update(UpdateLabelInput{Name: "New", Color: &color, Remark: &remark}, "actor-1")

		assert.Equal(t, "New", l.Name)
		assert.Equal(t, &color, l.Color)
		assert.Equal(t, &remark, l.Remark)
		assert.Equal(t, "LBL-1", l.Code)
		assert.Equal(t, "actor-1", *l.UpdatedByID)
	})
}

func TestLabel_SoftDelete(t *testing.T) {
	t.Parallel()

	t.Run("return label marked deleted when soft deleted", func(t *testing.T) {
		now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
		l := &Label{ID: "l-1"}

		l.SoftDelete("actor-1", now)

		assert.Equal(t, now, *l.DeletedAt)
		assert.Equal(t, "actor-1", *l.UpdatedByID)
	})
}
