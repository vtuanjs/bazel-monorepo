package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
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
		sut   *query
		mockQ *mock_custom_field_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		q := mock_custom_field_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &query{q: q}, mockQ: q}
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
