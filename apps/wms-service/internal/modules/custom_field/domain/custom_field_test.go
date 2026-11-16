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
		err := f.UpdateOptions(&extra, "actor-1")
		assert.True(t, errs.IsKey(err, "CUSTOM_FIELD_NOT_EDITABLE"))
		assert.Nil(t, f.ExtraData)
		assert.Nil(t, f.UpdatedByID)
	})

	t.Run("return error when select config is missing", func(t *testing.T) {
		f := &CustomField{Type: FieldTypeSelect}
		extra := []byte(`{}`)
		err := f.UpdateOptions(&extra, "actor-1")
		assert.True(t, errs.IsKey(err, "CUSTOM_FIELD_MISSING_CONFIG"))
		assert.Nil(t, f.ExtraData)
	})

	t.Run("return nil and apply options when field is SELECT with config", func(t *testing.T) {
		f := &CustomField{Type: FieldTypeSelect}
		extra := []byte(`{"selectConfig":{"options":["a"]}}`)
		err := f.UpdateOptions(&extra, "actor-1")
		assert.NoError(t, err)
		assert.Equal(t, &extra, f.ExtraData)
		assert.Equal(t, "actor-1", *f.UpdatedByID)
	})
}

func TestCustomField_SoftDelete(t *testing.T) {
	t.Parallel()

	t.Run("return field marked deleted when soft deleted", func(t *testing.T) {
		now := time.Now().UTC()
		f := &CustomField{ID: "f-1"}
		f.SoftDelete("actor-1", now)
		assert.Equal(t, now, *f.DeletedAt)
		assert.Equal(t, "actor-1", *f.UpdatedByID)
	})
}
