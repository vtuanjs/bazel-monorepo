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
	mock_metadata_usecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/usecase/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func TestCommand_CreateMetadata(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", "")

	type testSuite struct {
		sut         *command
		mockRepo    *mock_metadata_domain.MockMetadataRepository
		mockCounter *mock_metadata_usecase.MockCounterUsecase
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_metadata_domain.NewMockMetadataRepository(ctrl)
		mockCounter := mock_metadata_usecase.NewMockCounterUsecase(ctrl)
		return &testSuite{
			sut:         &command{repo: mockRepo, counter: mockCounter},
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
