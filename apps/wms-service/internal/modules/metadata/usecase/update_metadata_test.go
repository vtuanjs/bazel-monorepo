package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/domain"
	mock_metadata_domain "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/domain/mock"
	metadatadb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/repository/db"
	mock_metadata_repo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/repository/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestCommand_UpdateMetadata(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", "")

	type testSuite struct {
		sut      *command
		mockRepo *mock_metadata_domain.MockMetadataRepository
		mockQ    *mock_metadata_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_metadata_domain.NewMockMetadataRepository(ctrl)
		mockQ := mock_metadata_repo.NewMockQuerier(ctrl)
		return &testSuite{
			sut:      &command{repo: mockRepo, q: mockQ},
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
