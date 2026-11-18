package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestValidateFieldDefinition(t *testing.T) {
	t.Parallel()

	t.Run("return nil when type is known and options fit", func(t *testing.T) {
		assert.NoError(t, ValidateFieldDefinition("SELECT", []byte(`[{"value":"a"}]`)))
	})

	t.Run("return validation error when field type is unknown", func(t *testing.T) {
		err := ValidateFieldDefinition("DATE", nil)
		assert.True(t, errs.IsValidationError(err))
		assert.True(t, errs.IsKey(err, "RULE_FIELD_TYPE_INVALID"))
	})

	t.Run("return validation error when options do not fit type", func(t *testing.T) {
		err := ValidateFieldDefinition("NUMBER", []byte(`[{"value":"a"}]`))
		assert.True(t, errs.IsValidationError(err))
		assert.True(t, errs.IsKey(err, "RULE_FIELD_OPTIONS_NOT_ALLOWED"))
	})
}

func TestCreateRuleLabelField(t *testing.T) {
	t.Parallel()

	t.Run("return field with actor as creator and updater when input is valid", func(t *testing.T) {
		f, err := CreateRuleLabelField(CreateRuleLabelFieldInput{LabelID: "l1", Key: "amount", FieldType: "NUMBER", SortOrder: 2}, "actor-1")
		assert.NoError(t, err)
		assert.NotEmpty(t, f.ID)
		assert.Equal(t, "l1", f.LabelID)
		assert.Equal(t, "amount", f.Key)
		assert.Equal(t, "NUMBER", f.FieldType)
		assert.Equal(t, int32(2), f.SortOrder)
		assert.Equal(t, "actor-1", f.CreatedByID)
		assert.Equal(t, "actor-1", f.UpdatedByID)
	})

	t.Run("return validation error when key is empty", func(t *testing.T) {
		f, err := CreateRuleLabelField(CreateRuleLabelFieldInput{LabelID: "l1", FieldType: "NUMBER"}, "actor-1")
		assert.True(t, errs.IsKey(err, "RULE_FIELD_KEY_REQUIRED"))
		assert.Equal(t, RuleLabelField{}, f)
	})
}

func TestRuleLabelField_Update(t *testing.T) {
	t.Parallel()

	t.Run("return field with new definition when updated", func(t *testing.T) {
		f := RuleLabelField{ID: "f1", LabelID: "l1", Key: "tier", FieldType: "STRING", CreatedByID: "creator"}
		f.Update(UpdateRuleLabelFieldInput{ID: "f1", FieldType: "SELECT", Options: []byte(`[{"value":"a"}]`), SortOrder: 4})
		assert.Equal(t, "SELECT", f.FieldType)
		assert.Equal(t, []byte(`[{"value":"a"}]`), f.Options)
		assert.Equal(t, int32(4), f.SortOrder)
		assert.Equal(t, "tier", f.Key)
		assert.Equal(t, "l1", f.LabelID)
		assert.Equal(t, "creator", f.CreatedByID)
		assert.Empty(t, f.UpdatedByID)
	})
}

func TestRuleLabelField_SoftDelete(t *testing.T) {
	t.Parallel()

	t.Run("return field marked deleted at now", func(t *testing.T) {
		f := RuleLabelField{ID: "f1"}
		f.SoftDelete()
		if assert.NotNil(t, f.DeletedAt) {
			assert.WithinDuration(t, time.Now(), *f.DeletedAt, time.Second)
		}
		assert.Empty(t, f.UpdatedByID)
	})
}

func TestRuleLabelField_MarkUpdated(t *testing.T) {
	t.Parallel()

	t.Run("record actor and stamp updated_at in UTC without touching version", func(t *testing.T) {
		x := RuleLabelField{Version: 3}
		x.MarkUpdated("actor-1")
		assert.Equal(t, "actor-1", x.UpdatedByID)
		assert.WithinDuration(t, time.Now(), x.UpdatedAt, time.Second)
		assert.Equal(t, time.UTC, x.UpdatedAt.Location())
		assert.Equal(t, int32(3), x.Version)
	})
}
