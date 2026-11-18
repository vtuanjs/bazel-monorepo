package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestCustomField_UpdateOptions(t *testing.T) {
	t.Parallel()

	t.Run("return error when field is not SELECT", func(t *testing.T) {
		f := &CustomField{Type: FieldTypeText}
		extra := []byte(`{"selectConfig":{}}`)
		err := f.UpdateOptions(&extra)
		assert.True(t, errs.IsKey(err, "CUSTOM_FIELD_NOT_EDITABLE"))
		assert.Nil(t, f.ExtraData)
		assert.Nil(t, f.UpdatedByID)
	})

	t.Run("return error when select config is missing", func(t *testing.T) {
		f := &CustomField{Type: FieldTypeSelect}
		extra := []byte(`{}`)
		err := f.UpdateOptions(&extra)
		assert.True(t, errs.IsKey(err, "CUSTOM_FIELD_MISSING_CONFIG"))
		assert.Nil(t, f.ExtraData)
	})

	t.Run("return nil and apply options when field is SELECT with config", func(t *testing.T) {
		f := &CustomField{Type: FieldTypeSelect}
		extra := []byte(`{"selectConfig":{"options":["a"]}}`)
		err := f.UpdateOptions(&extra)
		assert.NoError(t, err)
		assert.Equal(t, &extra, f.ExtraData)
		assert.Nil(t, f.UpdatedByID)
	})
}

func TestCustomField_SoftDelete(t *testing.T) {
	t.Parallel()

	t.Run("return field marked deleted when soft deleted", func(t *testing.T) {
		f := &CustomField{ID: "f-1"}
		f.SoftDelete()
		assert.WithinDuration(t, time.Now(), *f.DeletedAt, time.Second)
		assert.Nil(t, f.UpdatedByID)
	})
}

func TestCustomField_MarkUpdated(t *testing.T) {
	t.Parallel()

	t.Run("record actor and stamp updated_at in UTC without touching version", func(t *testing.T) {
		x := CustomField{Version: 3}
		x.MarkUpdated("actor-1")
		if assert.NotNil(t, x.UpdatedByID) {
			assert.Equal(t, "actor-1", *x.UpdatedByID)
		}
		assert.WithinDuration(t, time.Now(), x.UpdatedAt, time.Second)
		assert.Equal(t, time.UTC, x.UpdatedAt.Location())
		assert.Equal(t, int32(3), x.Version)
	})
}
