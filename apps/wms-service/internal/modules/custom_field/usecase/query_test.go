package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/domain"
	customfielddb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/repository/db"
	mock_custom_field_repo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/repository/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestQuery_GetCustomField(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *Query
		mockQ *mock_custom_field_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		q := mock_custom_field_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &Query{q: q}, mockQ: q}
	}

	t.Run("return error when the query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().GetCustomFieldByID(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errBoom)
		// act
		out, err := s.sut.GetCustomField(ctx, "cf-1", "org-1")
		// assert
		assert.Nil(t, out)
		assert.ErrorIs(t, err, errBoom)
	})

	t.Run("return not found when there is no row", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().GetCustomFieldByID(gomock.Any(), gomock.Any(),
			customfielddb.GetCustomFieldByIDParams{ID: "cf-1", OrgID: "org-1"}).Return(nil, nil)
		// act
		out, err := s.sut.GetCustomField(ctx, "cf-1", "org-1")
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return the field with its extra data", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().GetCustomFieldByID(gomock.Any(), gomock.Any(), gomock.Any()).Return(
			&customfielddb.CustomField{
				ID: "cf-1", OrgID: "org-1", Name: "City",
				Type: customfielddb.CustomFieldTypeSELECT, ExtraData: bytesPtr(`{"selectConfig":{}}`),
			}, nil)
		// act
		out, err := s.sut.GetCustomField(ctx, "cf-1", "org-1")
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "City", out.Name)
		assert.JSONEq(t, `{"selectConfig":{}}`, string(out.ExtraData))
	})
}

func TestQuery_UniqueCustomField(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *Query
		mockQ *mock_custom_field_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		q := mock_custom_field_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &Query{q: q}, mockQ: q}
	}

	t.Run("reject an unknown type before querying", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange — no querier expectation
		// act
		unique, err := s.sut.UniqueCustomField(ctx, domain.UniqueCustomFieldInput{
			OrgID: "org-1", Name: "City", Type: "NOPE",
		})
		// assert
		assert.False(t, unique)
		assert.True(t, errs.IsValidationError(err))
	})

	t.Run("return error when the count fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().CountCustomFieldsByName(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(0), errBoom)
		// act
		unique, err := s.sut.UniqueCustomField(ctx, domain.UniqueCustomFieldInput{
			OrgID: "org-1", Name: "City", Type: domain.FieldTypeText,
		})
		// assert
		assert.False(t, unique)
		assert.ErrorIs(t, err, errBoom)
	})

	t.Run("report a free name as unique", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().CountCustomFieldsByName(gomock.Any(), gomock.Any(),
			customfielddb.CountCustomFieldsByNameParams{
				OrgID: "org-1", Type: customfielddb.CustomFieldTypeTEXT, Name: "City",
			}).Return(int64(0), nil)
		// act
		unique, err := s.sut.UniqueCustomField(ctx, domain.UniqueCustomFieldInput{
			OrgID: "org-1", Name: "City", Type: domain.FieldTypeText,
		})
		// assert
		assert.NoError(t, err)
		assert.True(t, unique)
	})

	t.Run("report a taken name as not unique", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().CountCustomFieldsByName(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(1), nil)
		// act
		unique, err := s.sut.UniqueCustomField(ctx, domain.UniqueCustomFieldInput{
			OrgID: "org-1", Name: "City", Type: domain.FieldTypeText,
		})
		// assert
		assert.NoError(t, err)
		assert.False(t, unique)
	})
}

func TestQuery_ListCustomFields(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *Query
		mockQ *mock_custom_field_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		q := mock_custom_field_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &Query{q: q}, mockQ: q}
	}

	t.Run("return error when the count fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().CountCustomFields(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(0), errBoom)
		// act
		list, total, err := s.sut.ListCustomFields(ctx, domain.ListCustomFieldsInput{OrgID: "org-1", Limit: 20})
		// assert
		assert.Nil(t, list)
		assert.Zero(t, total)
		assert.ErrorIs(t, err, errBoom)
	})

	t.Run("return error when the page query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().CountCustomFields(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(3), nil)
		s.mockQ.EXPECT().ListCustomFields(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errBoom)
		// act
		list, total, err := s.sut.ListCustomFields(ctx, domain.ListCustomFieldsInput{OrgID: "org-1", Limit: 20})
		// assert
		assert.Nil(t, list)
		assert.Zero(t, total)
		assert.ErrorIs(t, err, errBoom)
	})

	t.Run("skip the type and search filters when they are unset", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().CountCustomFields(gomock.Any(), gomock.Any(),
			customfielddb.CountCustomFieldsParams{OrgID: "org-1"}).Return(int64(0), nil)
		s.mockQ.EXPECT().ListCustomFields(gomock.Any(), gomock.Any(),
			customfielddb.ListCustomFieldsParams{OrgID: "org-1", Lmt: 20}).Return(nil, nil)
		// act
		list, total, err := s.sut.ListCustomFields(ctx, domain.ListCustomFieldsInput{OrgID: "org-1", Limit: 20})
		// assert
		assert.NoError(t, err)
		assert.Empty(t, list)
		assert.Zero(t, total)
	})

	t.Run("pass the type and search filters through when they are set", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		selectType := domain.FieldTypeSelect
		dbType := customfielddb.CustomFieldTypeSELECT
		search := "cit"
		s.mockQ.EXPECT().CountCustomFields(gomock.Any(), gomock.Any(),
			customfielddb.CountCustomFieldsParams{OrgID: "org-1", Type: &dbType, Search: &search}).Return(int64(1), nil)
		s.mockQ.EXPECT().ListCustomFields(gomock.Any(), gomock.Any(),
			customfielddb.ListCustomFieldsParams{OrgID: "org-1", Type: &dbType, Search: &search, Lmt: 10, Off: 10}).
			Return([]customfielddb.CustomField{{ID: "cf-1", OrgID: "org-1", Name: "City", Type: dbType}}, nil)
		// act
		list, total, err := s.sut.ListCustomFields(ctx, domain.ListCustomFieldsInput{
			OrgID: "org-1", Type: &selectType, Search: "cit", Limit: 10, Offset: 10,
		})
		// assert
		require.NoError(t, err)
		assert.EqualValues(t, 1, total)
		require.Len(t, list, 1)
		assert.Equal(t, "City", list[0].Name)
	})
}

func TestQuery_AllCustomFields(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *Query
		mockQ *mock_custom_field_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		q := mock_custom_field_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &Query{q: q}, mockQ: q}
	}

	t.Run("return error when the query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().AllCustomFields(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errBoom)
		// act
		list, err := s.sut.AllCustomFields(ctx, domain.AllCustomFieldsInput{OrgID: "org-1"})
		// assert
		assert.Nil(t, list)
		assert.ErrorIs(t, err, errBoom)
	})

	t.Run("return every field when no filter is set", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().AllCustomFields(gomock.Any(), gomock.Any(),
			customfielddb.AllCustomFieldsParams{OrgID: "org-1"}).
			Return([]customfielddb.CustomField{{ID: "cf-1"}, {ID: "cf-2"}}, nil)
		// act
		list, err := s.sut.AllCustomFields(ctx, domain.AllCustomFieldsInput{OrgID: "org-1"})
		// assert
		require.NoError(t, err)
		assert.Len(t, list, 2)
	})
}

func TestQuery_AllUnmappedCustomFields(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *Query
		mockQ *mock_custom_field_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		q := mock_custom_field_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &Query{q: q}, mockQ: q}
	}

	t.Run("reject an unknown entity before querying", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange — no querier expectation
		// act
		list, err := s.sut.AllUnmappedCustomFields(ctx, domain.AllUnmappedCustomFieldsInput{
			OrgID: "org-1", Entity: "NotAnEntity",
		})
		// assert
		assert.Nil(t, list)
		assert.True(t, errs.IsValidationError(err))
	})

	t.Run("reject an unknown mapping type", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		// act
		list, err := s.sut.AllUnmappedCustomFields(ctx, domain.AllUnmappedCustomFieldsInput{
			OrgID: "org-1", Entity: domain.EntityReceiptNote, MappingType: "NOPE",
		})
		// assert
		assert.Nil(t, list)
		assert.True(t, errs.IsValidationError(err))
	})

	t.Run("return error when the query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().AllUnmappedCustomFields(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errBoom)
		// act
		list, err := s.sut.AllUnmappedCustomFields(ctx, domain.AllUnmappedCustomFieldsInput{
			OrgID: "org-1", Entity: domain.EntityReceiptNote,
		})
		// assert
		assert.Nil(t, list)
		assert.ErrorIs(t, err, errBoom)
	})

	t.Run("exclude signature fields when the mapping type defaults to FIELD", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().AllUnmappedCustomFields(gomock.Any(), gomock.Any(),
			customfielddb.AllUnmappedCustomFieldsParams{
				OrgID:            "org-1",
				Entity:           customfielddb.CustomFieldEntityReceiptNote,
				SignatureOnly:    false,
				ExcludeSignature: true,
			}).Return([]customfielddb.CustomField{{ID: "cf-1"}}, nil)
		// act
		list, err := s.sut.AllUnmappedCustomFields(ctx, domain.AllUnmappedCustomFieldsInput{
			OrgID: "org-1", Entity: domain.EntityReceiptNote,
		})
		// assert
		require.NoError(t, err)
		assert.Len(t, list, 1)
	})

	t.Run("return only signature fields for a signature mapping", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().AllUnmappedCustomFields(gomock.Any(), gomock.Any(),
			customfielddb.AllUnmappedCustomFieldsParams{
				OrgID:            "org-1",
				Entity:           customfielddb.CustomFieldEntityPicklist,
				SignatureOnly:    true,
				ExcludeSignature: false,
			}).Return(nil, nil)
		// act
		list, err := s.sut.AllUnmappedCustomFields(ctx, domain.AllUnmappedCustomFieldsInput{
			OrgID: "org-1", Entity: domain.EntityPicklist, MappingType: domain.MappingTypeSignature,
		})
		// assert
		assert.NoError(t, err)
		assert.Empty(t, list)
	})
}

func TestQuery_GetCustomFieldMapping(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *Query
		mockQ *mock_custom_field_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		q := mock_custom_field_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &Query{q: q}, mockQ: q}
	}

	t.Run("return error when the query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().GetCustomFieldMappingByID(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errBoom)
		// act
		out, err := s.sut.GetCustomFieldMapping(ctx, "m-1", "org-1")
		// assert
		assert.Nil(t, out)
		assert.ErrorIs(t, err, errBoom)
	})

	t.Run("return not found when there is no row", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().GetCustomFieldMappingByID(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, nil)
		// act
		out, err := s.sut.GetCustomFieldMapping(ctx, "m-1", "org-1")
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return the mapping with its denormalised field snapshot", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		next := "m-2"
		s.mockQ.EXPECT().GetCustomFieldMappingByID(gomock.Any(), gomock.Any(), gomock.Any()).Return(
			&customfielddb.CustomFieldMapping{
				ID: "m-1", OrgID: "org-1",
				Entity:          customfielddb.CustomFieldEntityReceiptNote,
				Type:            customfielddb.CustomFieldMappingTypeFIELD,
				CustomFieldID:   "cf-1",
				CustomFieldName: "HoTen",
				CustomFieldType: customfielddb.CustomFieldTypeTEXT,
				DisplayName:     "Ho ten",
				IsHead:          true,
				Next:            &next,
			}, nil)
		// act
		out, err := s.sut.GetCustomFieldMapping(ctx, "m-1", "org-1")
		// assert
		require.NoError(t, err)
		assert.Equal(t, "HoTen", out.CustomFieldName)
		assert.Equal(t, "m-2", out.Next)
		assert.True(t, out.IsHead)
	})
}

func TestQuery_AllCustomFieldMappings(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *Query
		mockQ *mock_custom_field_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		q := mock_custom_field_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &Query{q: q}, mockQ: q}
	}

	t.Run("reject an unknown entity before querying", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange — no querier expectation
		// act
		list, err := s.sut.AllCustomFieldMappings(ctx, domain.AllCustomFieldMappingsInput{
			OrgID: "org-1", Entity: "NotAnEntity",
		})
		// assert
		assert.Nil(t, list)
		assert.True(t, errs.IsValidationError(err))
	})

	t.Run("return error when the query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().AllCustomFieldMappings(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errBoom)
		// act
		list, err := s.sut.AllCustomFieldMappings(ctx, domain.AllCustomFieldMappingsInput{
			OrgID: "org-1", Entity: domain.EntityReceiptNote,
		})
		// assert
		assert.Nil(t, list)
		assert.ErrorIs(t, err, errBoom)
	})

	t.Run("return the mappings in linked-list order, not row order", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange — rows come back in creation order
		s.mockQ.EXPECT().AllCustomFieldMappings(gomock.Any(), gomock.Any(),
			customfielddb.AllCustomFieldMappingsParams{
				OrgID:  "org-1",
				Entity: customfielddb.CustomFieldEntityReceiptNote,
			}).Return([]customfielddb.CustomFieldMapping{
			node("C", false, ""),
			node("A", true, "B"),
			node("B", false, "C"),
		}, nil)
		// act
		list, err := s.sut.AllCustomFieldMappings(ctx, domain.AllCustomFieldMappingsInput{
			OrgID: "org-1", Entity: domain.EntityReceiptNote,
		})
		// assert
		require.NoError(t, err)
		require.Len(t, list, 3)
		assert.Equal(t, []string{"A", "B", "C"}, []string{list[0].ID, list[1].ID, list[2].ID})
	})

	t.Run("pass the type, search and mobile filters through", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		mappingType := domain.MappingTypeSignature
		dbType := customfielddb.CustomFieldMappingTypeSIGNATURE
		search := "ky"
		s.mockQ.EXPECT().AllCustomFieldMappings(gomock.Any(), gomock.Any(),
			customfielddb.AllCustomFieldMappingsParams{
				OrgID:      "org-1",
				Entity:     customfielddb.CustomFieldEntityDeliveryNote,
				Type:       &dbType,
				Search:     &search,
				MobileOnly: true,
			}).Return(nil, nil)
		// act
		list, err := s.sut.AllCustomFieldMappings(ctx, domain.AllCustomFieldMappingsInput{
			OrgID: "org-1", Entity: domain.EntityDeliveryNote,
			Type: &mappingType, Search: "ky", MobileOnly: true,
		})
		// assert
		assert.NoError(t, err)
		assert.Empty(t, list)
	})
}
