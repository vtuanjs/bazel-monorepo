package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/domain"
	mock_metadata_domain "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/domain/mock"
	mock_metadata_repo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/repository/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestCommand_DeleteMetadata(t *testing.T) {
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
	})
}
