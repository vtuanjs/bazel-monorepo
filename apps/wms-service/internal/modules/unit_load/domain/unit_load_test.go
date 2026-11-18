package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestUnitLoad_Update(t *testing.T) {
	t.Parallel()

	t.Run("return nil and set status and items when version matches", func(t *testing.T) {
		items := []byte(`{"sku":"SKU-1"}`)
		ul := &UnitLoad{ID: "ul-1", Code: "UL-1", Status: StatusDraft, Version: 7}

		err := ul.Update(UpdateUnitLoadInput{Status: StatusActive, Items: items, Version: 7})

		assert.NoError(t, err)
		assert.Equal(t, StatusActive, ul.Status)
		assert.Equal(t, items, ul.Items)
		assert.Equal(t, int32(7), ul.Version)
		assert.Equal(t, "UL-1", ul.Code)
		assert.Nil(t, ul.UpdatedByID)
	})

	t.Run("return conflict and leave unit load unchanged when version is stale", func(t *testing.T) {
		ul := &UnitLoad{ID: "ul-1", Status: StatusDraft, Version: 7}

		err := ul.Update(UpdateUnitLoadInput{Status: StatusActive, Version: 3})

		assert.True(t, errs.IsConflictError(err))
		assert.True(t, errs.IsKey(err, "UNIT_LOAD_VERSION_MISMATCH"))
		assert.Equal(t, StatusDraft, ul.Status)
		assert.Nil(t, ul.UpdatedByID)
	})
}

func TestUnitLoad_SoftDelete(t *testing.T) {
	t.Parallel()

	t.Run("return nil and mark deleted when version matches", func(t *testing.T) {
		ul := &UnitLoad{ID: "ul-1", Version: 7}

		err := ul.SoftDelete(7)

		assert.NoError(t, err)
		assert.WithinDuration(t, time.Now(), *ul.DeletedAt, time.Second)
		assert.Nil(t, ul.UpdatedByID)
	})

	t.Run("return conflict and stay undeleted when version is stale", func(t *testing.T) {
		ul := &UnitLoad{ID: "ul-1", Version: 7}

		err := ul.SoftDelete(4)

		assert.True(t, errs.IsKey(err, "UNIT_LOAD_VERSION_MISMATCH"))
		assert.Nil(t, ul.DeletedAt)
	})
}

func TestUnitLoad_MarkUpdated(t *testing.T) {
	t.Parallel()

	t.Run("record actor and stamp updated_at in UTC without touching version", func(t *testing.T) {
		x := UnitLoad{Version: 3}
		x.MarkUpdated("actor-1")
		if assert.NotNil(t, x.UpdatedByID) {
			assert.Equal(t, "actor-1", *x.UpdatedByID)
		}
		assert.WithinDuration(t, time.Now(), x.UpdatedAt, time.Second)
		assert.Equal(t, time.UTC, x.UpdatedAt.Location())
		assert.Equal(t, int32(3), x.Version)
	})
}
