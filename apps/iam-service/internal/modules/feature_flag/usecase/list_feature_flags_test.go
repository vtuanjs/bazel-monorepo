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

func TestQuery_ListFeatureFlags(t *testing.T) {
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

	t.Run("return error when repo List fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		repoErr := errors.New("db error")
		in := domain.ListFeatureFlagsInput{Skip: 0, Limit: 10}
		s.mockRepo.EXPECT().List(ctx, in).Return(nil, repoErr)
		// act
		_, err := s.sut.ListFeatureFlags(ctx, in)
		// assert
		assert.ErrorIs(t, err, repoErr)
	})

	t.Run("return result when list succeeds", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.ListFeatureFlagsInput{Skip: 0, Limit: 10}
		result := &domain.ListFeatureFlagsResult{
			Items: []domain.FeatureFlag{{ID: "f1"}},
			Total: 1,
		}
		s.mockRepo.EXPECT().List(ctx, in).Return(result, nil)
		// act
		out, err := s.sut.ListFeatureFlags(ctx, in)
		// assert
		assert.Nil(t, err)
		assert.Equal(t, result, out)
	})
}
