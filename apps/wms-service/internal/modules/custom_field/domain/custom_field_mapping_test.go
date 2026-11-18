package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestCustomFieldMapping_UpdateDisplayRules(t *testing.T) {
	t.Parallel()

	t.Run("return error when display name is empty", func(t *testing.T) {
		m := &CustomFieldMapping{Type: MappingTypeField, DisplayName: "Old"}
		err := m.UpdateDisplayRules(DisplayRules{})
		assert.True(t, errs.IsKey(err, "CUSTOM_FIELD_MAPPING_DISPLAY_NAME_REQUIRED"))
		assert.Equal(t, "Old", m.DisplayName)
		assert.Nil(t, m.UpdatedByID)
	})

	t.Run("return nil and apply rules when rules are valid", func(t *testing.T) {
		m := &CustomFieldMapping{Type: MappingTypeField}
		err := m.UpdateDisplayRules(DisplayRules{DisplayName: "New", DisplayOnWeb: true, Required: true})
		assert.NoError(t, err)
		assert.Equal(t, "New", m.DisplayName)
		assert.True(t, m.DisplayOnWeb)
		assert.True(t, m.Required)
		assert.Nil(t, m.UpdatedByID)
	})
}

func TestCustomFieldMapping_AppendAfter(t *testing.T) {
	t.Parallel()

	t.Run("return head mapping when list has no tail", func(t *testing.T) {
		m := &CustomFieldMapping{ID: "m-1"}
		m.AppendAfter(nil)
		assert.True(t, m.IsHead)
	})

	t.Run("return non-head mapping when list has a tail", func(t *testing.T) {
		m := &CustomFieldMapping{ID: "m-2"}
		m.AppendAfter(&CustomFieldMapping{ID: "m-1"})
		assert.False(t, m.IsHead)
	})
}

func TestCustomFieldMapping_Relink(t *testing.T) {
	t.Parallel()

	t.Run("return mapping with pointers unchanged when nothing is set", func(t *testing.T) {
		next := "m-2"
		m := &CustomFieldMapping{IsHead: true, Next: &next}
		m.Relink(nil, nil, false)
		assert.True(t, m.IsHead)
		assert.Equal(t, &next, m.Next)
		assert.Nil(t, m.UpdatedByID)
	})

	t.Run("return mapping with head and next rewritten when both are set", func(t *testing.T) {
		old := "m-2"
		m := &CustomFieldMapping{IsHead: true, Next: &old}
		isHead := false
		m.Relink(&isHead, nil, true)
		assert.False(t, m.IsHead)
		assert.Nil(t, m.Next)
	})
}

func TestCustomFieldMapping_SoftDelete(t *testing.T) {
	t.Parallel()

	t.Run("return detached deleted mapping when soft deleted", func(t *testing.T) {
		next := "m-2"
		m := &CustomFieldMapping{ID: "m-1", IsHead: true, Next: &next}
		m.SoftDelete()
		assert.False(t, m.IsHead)
		assert.Nil(t, m.Next)
		assert.WithinDuration(t, time.Now(), *m.DeletedAt, time.Second)
		assert.Nil(t, m.UpdatedByID)
	})
}

func TestCustomFieldMapping_ValidateMoveBefore(t *testing.T) {
	t.Parallel()

	t.Run("return error when target is the mapping itself", func(t *testing.T) {
		m := &CustomFieldMapping{ID: "m-1"}
		assert.True(t, errs.IsKey(m.ValidateMoveBefore("m-1"), "CUSTOM_FIELD_MAPPING_INVALID_TARGET"))
	})

	t.Run("return nil when target is another mapping", func(t *testing.T) {
		m := &CustomFieldMapping{ID: "m-1"}
		assert.NoError(t, m.ValidateMoveBefore("m-2"))
	})
}

func TestCustomFieldMapping_ValidateSameList(t *testing.T) {
	t.Parallel()

	t.Run("return error when target belongs to another entity", func(t *testing.T) {
		m := &CustomFieldMapping{Entity: EntityReceiptNote, Type: MappingTypeField}
		err := m.ValidateSameList(CustomFieldMapping{Entity: EntityPicklist, Type: MappingTypeField})
		assert.True(t, errs.IsKey(err, "CUSTOM_FIELD_MAPPING_INVALID_TARGET"))
	})

	t.Run("return error when target has another mapping type", func(t *testing.T) {
		m := &CustomFieldMapping{Entity: EntityReceiptNote, Type: MappingTypeField}
		err := m.ValidateSameList(CustomFieldMapping{Entity: EntityReceiptNote, Type: MappingTypeSignature})
		assert.True(t, errs.IsKey(err, "CUSTOM_FIELD_MAPPING_INVALID_TARGET"))
	})

	t.Run("return nil when target is in the same list", func(t *testing.T) {
		m := &CustomFieldMapping{Entity: EntityReceiptNote, Type: MappingTypeField}
		assert.NoError(t, m.ValidateSameList(CustomFieldMapping{Entity: EntityReceiptNote, Type: MappingTypeField}))
	})
}

func TestCustomFieldMapping_MarkUpdated(t *testing.T) {
	t.Parallel()

	t.Run("record actor and stamp updated_at in UTC without touching version", func(t *testing.T) {
		x := CustomFieldMapping{Version: 3}
		x.MarkUpdated("actor-1")
		if assert.NotNil(t, x.UpdatedByID) {
			assert.Equal(t, "actor-1", *x.UpdatedByID)
		}
		assert.WithinDuration(t, time.Now(), x.UpdatedAt, time.Second)
		assert.Equal(t, time.UTC, x.UpdatedAt.Location())
		assert.Equal(t, int32(3), x.Version)
	})
}
