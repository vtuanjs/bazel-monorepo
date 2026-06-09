package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	mock_feature_flag_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/domain/mock"
	"go.uber.org/mock/gomock"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/domain"
)

func TestQuery_GetFeatureFlag(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut      *query
		mockRepo *mock_feature_flag_domain.MockFeatureFlagRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_feature_flag_domain.NewMockFeatureFlagRepository(ctrl)
		return &testSuite{
			sut:      &query{repo: mockRepo},
			mockRepo: mockRepo,
		}
	}

	t.Run("return error when flag not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		repoErr := errors.New("not found")
		s.mockRepo.EXPECT().GetByID(ctx, "f1").Return(nil, repoErr)
		// act
		_, err := s.sut.GetFeatureFlag(ctx, "f1")
		// assert
		assert.ErrorIs(t, err, repoErr)
	})

	t.Run("return feature flag when found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		flag := &domain.FeatureFlag{ID: "f1", Name: "my-flag"}
		s.mockRepo.EXPECT().GetByID(ctx, "f1").Return(flag, nil)
		// act
		out, err := s.sut.GetFeatureFlag(ctx, "f1")
		// assert
		assert.Nil(t, err)
		assert.Equal(t, flag, out)
	})
}
