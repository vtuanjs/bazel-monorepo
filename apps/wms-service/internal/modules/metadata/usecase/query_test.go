package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/domain"
	metadatadb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/repository/db"
	mock_metadata_repo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/repository/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestQuery_GetMetadata(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *Query
		mockQ *mock_metadata_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockQ := mock_metadata_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &Query{q: mockQ}, mockQ: mockQ}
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

func TestQuery_ListMetadata(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *Query
		mockQ *mock_metadata_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockQ := mock_metadata_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &Query{q: mockQ}, mockQ: mockQ}
	}

	t.Run("return error when the count query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().CountMetadata(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(int64(0), errors.New("db down"))
		// act
		out, total, err := s.sut.ListMetadata(ctx, domain.ListMetadataInput{OrgID: "org-1"})
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
		assert.Equal(t, int32(0), total)
	})

	t.Run("return error when the list query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().CountMetadata(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(2), nil)
		s.mockQ.EXPECT().ListMetadata(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, errors.New("db down"))
		// act
		out, _, err := s.sut.ListMetadata(ctx, domain.ListMetadataInput{OrgID: "org-1"})
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("omit the type and search clauses when they are empty", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange — nil filters make the dynamic query skip those clauses
		expected := metadatadb.CountMetadataParams{OrgID: "org-1", Type: nil, Search: nil}
		s.mockQ.EXPECT().CountMetadata(gomock.Any(), gomock.Any(), expected).Return(int64(0), nil)
		s.mockQ.EXPECT().ListMetadata(gomock.Any(), gomock.Any(), metadatadb.ListMetadataParams{
			OrgID: "org-1", Type: nil, Search: nil, Lmt: 20, Off: 0,
		}).Return(nil, nil)
		// act
		_, _, err := s.sut.ListMetadata(ctx, domain.ListMetadataInput{OrgID: "org-1", Limit: 20})
		// assert
		assert.NoError(t, err)
	})

	t.Run("pass the type filter through as the sqlc enum", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		uom := domain.TypeProductUOM
		dbUom := metadatadb.MetadataTypeProductUOM
		s.mockQ.EXPECT().CountMetadata(gomock.Any(), gomock.Any(), metadatadb.CountMetadataParams{
			OrgID: "org-1", Type: &dbUom, Search: strPtr("box"),
		}).Return(int64(1), nil)
		s.mockQ.EXPECT().ListMetadata(gomock.Any(), gomock.Any(), gomock.Any()).
			Return([]metadatadb.Metadata{{ID: "md-1", OrgID: "org-1", En: "box", Type: dbUom, No: 3}}, nil)
		// act
		out, total, err := s.sut.ListMetadata(ctx, domain.ListMetadataInput{
			OrgID: "org-1", Type: &uom, Search: "box", Limit: 20,
		})
		// assert
		assert.NoError(t, err)
		assert.Equal(t, int32(1), total)
		assert.Len(t, out, 1)
		assert.Equal(t, "box", out[0].En)
		assert.Equal(t, "ProductUOM", out[0].Type)
	})
}

func TestQuery_AllMetadata(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	t.Run("return error when the query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		mockQ := mock_metadata_repo.NewMockQuerier(ctrl)
		sut := &Query{q: mockQ}
		// arrange
		mockQ.EXPECT().AllMetadata(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, errors.New("db down"))
		// act
		out, err := sut.AllMetadata(ctx, domain.AllMetadataInput{OrgID: "org-1"})
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return every matching entry unpaged", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		mockQ := mock_metadata_repo.NewMockQuerier(ctrl)
		sut := &Query{q: mockQ}
		// arrange
		mockQ.EXPECT().AllMetadata(gomock.Any(), gomock.Any(), gomock.Any()).
			Return([]metadatadb.Metadata{
				{ID: "md-1", En: "box", Type: metadatadb.MetadataTypeProductUOM},
				{ID: "md-2", En: "pallet", Type: metadatadb.MetadataTypeProductUOM},
			}, nil)
		// act
		out, err := sut.AllMetadata(ctx, domain.AllMetadataInput{OrgID: "org-1"})
		// assert
		assert.NoError(t, err)
		assert.Len(t, out, 2)
	})
}
