package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	metadatadb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/repository/db"
	mock_metadata_repo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/repository/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestQuery_GetMetadata(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *query
		mockQ *mock_metadata_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockQ := mock_metadata_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &query{q: mockQ}, mockQ: mockQ}
	}

	t.Run("return error when the lookup fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().GetMetadataByID(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, errors.New("db down"))
		// act
		out, err := s.sut.GetMetadata(ctx, "md-1", "org-1")
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return not found when the row is missing", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange — a plain SELECT :one yields (nil, nil) on no rows
		s.mockQ.EXPECT().GetMetadataByID(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, nil)
		// act
		out, err := s.sut.GetMetadata(ctx, "md-1", "org-1")
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("report is_used when a product references the uom", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().GetMetadataByID(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(&metadatadb.Metadata{
				ID: "md-1", OrgID: "org-1", En: "box", Type: metadatadb.MetadataTypeProductUOM,
			}, nil)
		s.mockQ.EXPECT().CountProductsUsingUom(gomock.Any(), gomock.Any(), metadatadb.CountProductsUsingUomParams{
			OrgID: "org-1", Uom: strPtr("box"),
		}).Return(int64(2), nil)
		// act
		out, err := s.sut.GetMetadata(ctx, "md-1", "org-1")
		// assert
		assert.NoError(t, err)
		assert.True(t, out.IsUsed)
	})

	t.Run("report is_used false for types no product can reference", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange — no CountProductsUsingUom expectation: it must not be called
		s.mockQ.EXPECT().GetMetadataByID(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(&metadatadb.Metadata{
				ID: "md-1", OrgID: "org-1", En: "Fragile", Type: metadatadb.MetadataTypeLabel,
			}, nil)
		// act
		out, err := s.sut.GetMetadata(ctx, "md-1", "org-1")
		// assert
		assert.NoError(t, err)
		assert.False(t, out.IsUsed)
	})

	t.Run("return error when the usage check fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().GetMetadataByID(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(&metadatadb.Metadata{
				ID: "md-1", OrgID: "org-1", En: "box", Type: metadatadb.MetadataTypeProductUOM,
			}, nil)
		s.mockQ.EXPECT().CountProductsUsingUom(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(int64(0), errors.New("db down"))
		// act
		out, err := s.sut.GetMetadata(ctx, "md-1", "org-1")
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})
}
