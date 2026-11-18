package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func notInUse() (bool, error) { return false, nil }

func TestCreateMetadataInput_Validate(t *testing.T) {
	t.Parallel()

	t.Run("return error when type is unknown", func(t *testing.T) {
		err := CreateMetadataInput{Type: "Bogus"}.Validate()
		assert.True(t, errs.IsKey(err, "METADATA_INVALID_TYPE"))
	})

	t.Run("return nil when type is known", func(t *testing.T) {
		assert.NoError(t, CreateMetadataInput{Type: TypeLabel}.Validate())
	})
}

func TestNewMetadata(t *testing.T) {
	t.Parallel()

	t.Run("return user metadata with offset number when created", func(t *testing.T) {
		m := NewMetadata("org-1", CreateMetadataInput{Type: TypeLabel, Vi: "Nhãn", En: "Label"}, 5, "actor-1")
		assert.NotEmpty(t, m.ID)
		assert.Equal(t, int32(1005), m.No)
		assert.False(t, m.System)
		assert.Equal(t, "Label", m.En)
		assert.Equal(t, "actor-1", *m.CreatedByID)
	})

	t.Run("return lower-cased names when type is ProductUOM", func(t *testing.T) {
		m := NewMetadata("org-1", CreateMetadataInput{Type: TypeProductUOM, Vi: "BỘ", En: "SET"}, 1, "actor-1")
		assert.Equal(t, "bộ", m.Vi)
		assert.Equal(t, "set", m.En)
	})
}

func TestNewSystemMetadata(t *testing.T) {
	t.Parallel()

	t.Run("return system metadata with abr when abr given", func(t *testing.T) {
		m := NewSystemMetadata("org-1", TypeProductUOM, 1, "bộ", "set", "SET", "actor-1")
		assert.NotEmpty(t, m.ID)
		assert.True(t, m.System)
		assert.Equal(t, int32(1), m.No)
		assert.Equal(t, "SET", *m.Abr)
		assert.Equal(t, "actor-1", *m.CreatedByID)
		assert.Equal(t, "actor-1", *m.UpdatedByID)
	})

	t.Run("return system metadata without abr when abr empty", func(t *testing.T) {
		m := NewSystemMetadata("org-1", TypeProductType, 2, "Đồ chơi", "Toys", "", "actor-1")
		assert.Nil(t, m.Abr)
	})
}

func TestMetadata_Update(t *testing.T) {
	t.Parallel()

	in := UpdateMetadataInput{Vi: "MỚI", En: "NEW"}

	t.Run("return error and skip in-use check when metadata is system", func(t *testing.T) {
		m := &Metadata{System: true}
		called := false
		err := m.Update(in, func() (bool, error) { called = true; return false, nil })
		assert.True(t, errs.IsKey(err, "METADATA_SYSTEM_READONLY"))
		assert.Equal(t, "system metadata cannot be modified", err.(*errs.Error).Message)
		assert.False(t, called)
	})

	t.Run("return error when in-use check fails", func(t *testing.T) {
		m := &Metadata{}
		err := m.Update(in, func() (bool, error) { return false, errors.New("db error") })
		assert.EqualError(t, err, "db error")
	})

	t.Run("return error when metadata is in use", func(t *testing.T) {
		m := &Metadata{En: "old"}
		err := m.Update(in, func() (bool, error) { return true, nil })
		assert.True(t, errs.IsKey(err, "METADATA_IN_USE"))
		assert.Equal(t, "old", m.En)
	})

	t.Run("return nil and apply lower-cased names when type is ProductUOM", func(t *testing.T) {
		abr := "X"
		m := &Metadata{Type: TypeProductUOM}
		err := m.Update(UpdateMetadataInput{Vi: "MỚI", En: "NEW", Abr: &abr}, notInUse)
		assert.NoError(t, err)
		assert.Equal(t, "mới", m.Vi)
		assert.Equal(t, "new", m.En)
		assert.Equal(t, &abr, m.Abr)
		assert.Nil(t, m.UpdatedByID)
	})

	t.Run("return nil and keep names when type is not ProductUOM", func(t *testing.T) {
		m := &Metadata{Type: TypeLabel}
		assert.NoError(t, m.Update(in, notInUse))
		assert.Equal(t, "NEW", m.En)
	})
}

func TestMetadata_SoftDelete(t *testing.T) {
	t.Parallel()

	t.Run("return error when metadata is system", func(t *testing.T) {
		m := &Metadata{System: true}
		err := m.SoftDelete(notInUse)
		assert.True(t, errs.IsKey(err, "METADATA_SYSTEM_READONLY"))
		assert.Equal(t, "system metadata cannot be deleted", err.(*errs.Error).Message)
		assert.Nil(t, m.DeletedAt)
	})

	t.Run("return error when metadata is in use", func(t *testing.T) {
		m := &Metadata{}
		err := m.SoftDelete(func() (bool, error) { return true, nil })
		assert.True(t, errs.IsKey(err, "METADATA_IN_USE"))
		assert.Equal(t, "metadata is referenced by a product and cannot be deleted", err.(*errs.Error).Message)
	})

	t.Run("return nil and mark deleted when metadata is unused", func(t *testing.T) {
		m := &Metadata{}
		assert.NoError(t, m.SoftDelete(notInUse))
		assert.WithinDuration(t, time.Now(), *m.DeletedAt, time.Second)
		assert.Nil(t, m.UpdatedByID)
	})
}

func TestMetadata_MarkUpdated(t *testing.T) {
	t.Parallel()

	t.Run("record actor and stamp updated_at in UTC without touching version", func(t *testing.T) {
		x := Metadata{Version: 3}
		x.MarkUpdated("actor-1")
		if assert.NotNil(t, x.UpdatedByID) {
			assert.Equal(t, "actor-1", *x.UpdatedByID)
		}
		assert.WithinDuration(t, time.Now(), x.UpdatedAt, time.Second)
		assert.Equal(t, time.UTC, x.UpdatedAt.Location())
		assert.Equal(t, int32(3), x.Version)
	})
}
