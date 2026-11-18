package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/domain"
	mock_metadata_domain "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/domain/mock"
	metadatadb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/repository/db"
	mock_metadata_repo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/repository/mock"
	mock_metadata_usecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/usecase/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestCommand_CreateMetadata(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", "")

	type testSuite struct {
		sut         *Command
		mockRepo    *mock_metadata_domain.MockMetadataRepository
		mockCounter *mock_metadata_usecase.MockCounterUsecase
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_metadata_domain.NewMockMetadataRepository(ctrl)
		mockCounter := mock_metadata_usecase.NewMockCounterUsecase(ctrl)
		return &testSuite{
			sut:         &Command{repo: mockRepo, counter: mockCounter},
			mockRepo:    mockRepo,
			mockCounter: mockCounter,
		}
	}

	validInput := domain.CreateMetadataInput{
		OrgID: "org-1",
		Vi:    "thùng",
		En:    "carton",
		Type:  domain.TypeProductUOM,
	}

	t.Run("reject an unknown metadata type before touching the counter", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// act
		out, err := s.sut.CreateMetadata(ctx, domain.CreateMetadataInput{
			OrgID: "org-1",
			Type:  domain.Type("NotAType"),
		})
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return error when the counter fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockCounter.EXPECT().NextCount(ctx, "org-1", "ProductUOM").Return(int32(0), errors.New("counter down"))
		// act
		out, err := s.sut.CreateMetadata(ctx, validInput)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("offset the counter by 1000 to stay above seeded system rows", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockCounter.EXPECT().NextCount(ctx, "org-1", "ProductUOM").Return(int32(7), nil)
		s.mockRepo.EXPECT().InsertMetadata(gomock.Any(), gomock.Any()).DoAndReturn(
			func(_ context.Context, m *domain.Metadata) (*domain.Metadata, error) {
				assert.Equal(t, int32(1007), m.No)
				assert.False(t, m.System)
				assert.Equal(t, "actor-1", *m.CreatedByID)
				return m, nil
			})
		// act
		out, err := s.sut.CreateMetadata(ctx, validInput)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, int32(1007), out.No)
	})

	t.Run("lower-case unit-of-measure names", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockCounter.EXPECT().NextCount(ctx, "org-1", "ProductUOM").Return(int32(1), nil)
		s.mockRepo.EXPECT().InsertMetadata(gomock.Any(), gomock.Any()).DoAndReturn(
			func(_ context.Context, m *domain.Metadata) (*domain.Metadata, error) {
				assert.Equal(t, "carton", m.En)
				assert.Equal(t, "thùng", m.Vi)
				return m, nil
			})
		// act
		_, err := s.sut.CreateMetadata(ctx, domain.CreateMetadataInput{
			OrgID: "org-1",
			Vi:    "THÙNG",
			En:    "CARTON",
			Type:  domain.TypeProductUOM,
		})
		// assert
		assert.NoError(t, err)
	})

	t.Run("preserve casing for non-UOM types", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockCounter.EXPECT().NextCount(ctx, "org-1", "ProductType").Return(int32(1), nil)
		s.mockRepo.EXPECT().InsertMetadata(gomock.Any(), gomock.Any()).DoAndReturn(
			func(_ context.Context, m *domain.Metadata) (*domain.Metadata, error) {
				assert.Equal(t, "Men Clothes", m.En)
				return m, nil
			})
		// act
		_, err := s.sut.CreateMetadata(ctx, domain.CreateMetadataInput{
			OrgID: "org-1",
			Vi:    "Quần áo nam giới",
			En:    "Men Clothes",
			Type:  domain.TypeProductType,
		})
		// assert
		assert.NoError(t, err)
	})
}

func TestCommand_UpdateMetadata(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", "")

	type testSuite struct {
		sut      *Command
		mockRepo *mock_metadata_domain.MockMetadataRepository
		mockQ    *mock_metadata_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_metadata_domain.NewMockMetadataRepository(ctrl)
		mockQ := mock_metadata_repo.NewMockQuerier(ctrl)
		return &testSuite{
			sut:      &Command{repo: mockRepo, q: mockQ},
			mockRepo: mockRepo,
			mockQ:    mockQ,
		}
	}

	input := domain.UpdateMetadataInput{
		ID:    "md-1",
		OrgID: "org-1",
		Vi:    "THÙNG",
		En:    "CARTON",
	}

	// runMutation makes the repo mock behave like the real RetryUpdate: it
	// hands the loaded aggregate to the closure and returns the mutated value.
	runMutation := func(s *testSuite, loaded *domain.Metadata) {
		s.mockRepo.EXPECT().RetryUpdateMetadata(gomock.Any(), "md-1", "org-1", gomock.Any()).DoAndReturn(
			func(_ context.Context, _, _ string, mutateFn func(*domain.Metadata) error) (*domain.Metadata, error) {
				if err := mutateFn(loaded); err != nil {
					return nil, err
				}
				return loaded, nil
			})
	}

	t.Run("refuse to modify seeded system entries", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		runMutation(s, &domain.Metadata{ID: "md-1", OrgID: "org-1", System: true, Type: domain.TypeProductUOM})
		// act
		out, err := s.sut.UpdateMetadata(ctx, input)
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsForbiddenError(err))
	})

	t.Run("refuse to modify an entry a product references", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		loaded := &domain.Metadata{ID: "md-1", OrgID: "org-1", En: "carton", Type: domain.TypeProductUOM}
		runMutation(s, loaded)
		s.mockQ.EXPECT().
			CountProductsUsingUom(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(int64(3), nil)
		// act
		out, err := s.sut.UpdateMetadata(ctx, input)
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsForbiddenError(err))
	})

	t.Run("lower-case UOM names and stamp the actor", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		loaded := &domain.Metadata{ID: "md-1", OrgID: "org-1", En: "carton", Type: domain.TypeProductUOM}
		runMutation(s, loaded)
		s.mockQ.EXPECT().
			CountProductsUsingUom(gomock.Any(), gomock.Any(), metadatadb.CountProductsUsingUomParams{
				OrgID: "org-1",
				Uom:   strPtr("carton"),
			}).
			Return(int64(0), nil)
		// act
		out, err := s.sut.UpdateMetadata(ctx, input)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "carton", out.En)
		assert.Equal(t, "thùng", out.Vi)
		assert.Equal(t, "actor-1", *loaded.UpdatedByID)
		assert.WithinDuration(t, time.Now(), loaded.UpdatedAt, time.Second)
	})

	t.Run("skip the usage check for types products cannot reference", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange — no CountProductsUsingUom expectation: it must not be called
		loaded := &domain.Metadata{ID: "md-1", OrgID: "org-1", En: "Pallet", Type: domain.TypeLabel}
		runMutation(s, loaded)
		// act
		out, err := s.sut.UpdateMetadata(ctx, input)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "CARTON", out.En) // non-UOM types keep their casing
	})
}

func strPtr(s string) *string { return &s }

func TestCommand_DeleteMetadata(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", "")

	type testSuite struct {
		sut      *Command
		mockRepo *mock_metadata_domain.MockMetadataRepository
		mockQ    *mock_metadata_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_metadata_domain.NewMockMetadataRepository(ctrl)
		mockQ := mock_metadata_repo.NewMockQuerier(ctrl)
		return &testSuite{
			sut:      &Command{repo: mockRepo, q: mockQ},
			mockRepo: mockRepo,
			mockQ:    mockQ,
		}
	}

	input := domain.DeleteMetadataInput{ID: "md-1", OrgID: "org-1"}

	runMutation := func(s *testSuite, loaded *domain.Metadata) {
		s.mockRepo.EXPECT().RetryUpdateMetadata(gomock.Any(), "md-1", "org-1", gomock.Any()).DoAndReturn(
			func(_ context.Context, _, _ string, mutateFn func(*domain.Metadata) error) (*domain.Metadata, error) {
				if err := mutateFn(loaded); err != nil {
					return nil, err
				}
				return loaded, nil
			})
	}

	t.Run("refuse to delete seeded system entries", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		runMutation(s, &domain.Metadata{ID: "md-1", OrgID: "org-1", System: true, Type: domain.TypeProductUOM})
		// act
		err := s.sut.DeleteMetadata(ctx, input)
		// assert
		assert.True(t, errs.IsForbiddenError(err))
	})

	t.Run("refuse to delete an entry a product references", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		runMutation(s, &domain.Metadata{ID: "md-1", OrgID: "org-1", En: "carton", Type: domain.TypeProductUOM})
		s.mockQ.EXPECT().
			CountProductsUsingUom(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(int64(1), nil)
		// act
		err := s.sut.DeleteMetadata(ctx, input)
		// assert
		assert.True(t, errs.IsForbiddenError(err))
	})

	t.Run("soft delete an unused entry", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		loaded := &domain.Metadata{ID: "md-1", OrgID: "org-1", En: "carton", Type: domain.TypeProductUOM}
		runMutation(s, loaded)
		s.mockQ.EXPECT().
			CountProductsUsingUom(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(int64(0), nil)
		// act
		err := s.sut.DeleteMetadata(ctx, input)
		// assert
		assert.NoError(t, err)
		assert.NotNil(t, loaded.DeletedAt)
		assert.Equal(t, "actor-1", *loaded.UpdatedByID)
		assert.WithinDuration(t, time.Now(), loaded.UpdatedAt, time.Second)
	})
}
