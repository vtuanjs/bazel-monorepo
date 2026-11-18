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

		l.Update(UpdateLabelInput{Name: "New", Color: &color, Remark: &remark})

		assert.Equal(t, "New", l.Name)
		assert.Equal(t, &color, l.Color)
		assert.Equal(t, &remark, l.Remark)
		assert.Equal(t, "LBL-1", l.Code)
		assert.Nil(t, l.UpdatedByID)
	})
}

func TestLabel_SoftDelete(t *testing.T) {
	t.Parallel()

	t.Run("return label marked deleted when soft deleted", func(t *testing.T) {
		l := &Label{ID: "l-1"}

		l.SoftDelete()

		assert.WithinDuration(t, time.Now(), *l.DeletedAt, time.Second)
		assert.Nil(t, l.UpdatedByID)
	})
}

func TestLabel_MarkUpdated(t *testing.T) {
	t.Parallel()

	t.Run("record actor and stamp updated_at in UTC without touching version", func(t *testing.T) {
		x := Label{Version: 3}
		x.MarkUpdated("actor-1")
		if assert.NotNil(t, x.UpdatedByID) {
			assert.Equal(t, "actor-1", *x.UpdatedByID)
		}
		assert.WithinDuration(t, time.Now(), x.UpdatedAt, time.Second)
		assert.Equal(t, time.UTC, x.UpdatedAt.Location())
		assert.Equal(t, int32(3), x.Version)
	})
}
