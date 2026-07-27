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

func TestQuery_AllCustomFields(t *testing.T) {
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
