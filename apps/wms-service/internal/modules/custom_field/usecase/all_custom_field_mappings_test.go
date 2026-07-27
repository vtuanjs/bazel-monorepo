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

func TestQuery_GetCustomFieldMapping(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *query
		mockQ *mock_custom_field_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		q := mock_custom_field_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &query{q: q}, mockQ: q}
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
		sut   *query
		mockQ *mock_custom_field_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		q := mock_custom_field_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &query{q: q}, mockQ: q}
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
