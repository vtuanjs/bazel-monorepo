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
)

func TestQuery_ListCustomFields(t *testing.T) {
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
