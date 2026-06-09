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
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestQuery_IsFeatureEnabled(t *testing.T) {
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

	t.Run("return false when flag not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		notFound := errs.NewNotFoundError("FEATURE_FLAG_NOT_FOUND", "feature flag not found", nil)
		s.mockRepo.EXPECT().GetByName(ctx, "flag1").Return(nil, notFound)
		// act
		enabled, err := s.sut.IsFeatureEnabled(ctx, "flag1", "org1")
		// assert
		assert.Nil(t, err)
		assert.False(t, enabled)
	})

	t.Run("return error when repo returns unexpected error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		repoErr := errors.New("db error")
		s.mockRepo.EXPECT().GetByName(ctx, "flag1").Return(nil, repoErr)
		// act
		enabled, err := s.sut.IsFeatureEnabled(ctx, "flag1", "org1")
		// assert
		assert.ErrorIs(t, err, repoErr)
		assert.False(t, enabled)
	})

	t.Run("return false when flag is deleted", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		now := time.Now()
		flag := &domain.FeatureFlag{ID: "f1", Enabled: true, DeletedAt: &now}
		s.mockRepo.EXPECT().GetByName(ctx, "flag1").Return(flag, nil)
		// act
		enabled, err := s.sut.IsFeatureEnabled(ctx, "flag1", "org1")
		// assert
		assert.Nil(t, err)
		assert.False(t, enabled)
	})

	t.Run("return false when flag is disabled", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		flag := &domain.FeatureFlag{ID: "f1", Enabled: false}
		s.mockRepo.EXPECT().GetByName(ctx, "flag1").Return(flag, nil)
		// act
		enabled, err := s.sut.IsFeatureEnabled(ctx, "flag1", "org1")
		// assert
		assert.Nil(t, err)
		assert.False(t, enabled)
	})

	t.Run("return true when org is in explicit allowlist", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		flag := &domain.FeatureFlag{ID: "f1", Enabled: true}
		s.mockRepo.EXPECT().GetByName(ctx, "flag1").Return(flag, nil)
		s.mockRepo.EXPECT().ExistsFeatureFlagOrg(ctx, "f1", "org1").Return(true, nil)
		// act
		enabled, err := s.sut.IsFeatureEnabled(ctx, "flag1", "org1")
		// assert
		assert.Nil(t, err)
		assert.True(t, enabled)
	})

	t.Run("return error when ExistsFeatureFlagOrg fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		flag := &domain.FeatureFlag{ID: "f1", Enabled: true}
		repoErr := errors.New("db error")
		s.mockRepo.EXPECT().GetByName(ctx, "flag1").Return(flag, nil)
		s.mockRepo.EXPECT().ExistsFeatureFlagOrg(ctx, "f1", "org1").Return(false, repoErr)
		// act
		enabled, err := s.sut.IsFeatureEnabled(ctx, "flag1", "org1")
		// assert
		assert.ErrorIs(t, err, repoErr)
		assert.False(t, enabled)
	})

	t.Run("return true when org percentage is 100", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		flag := &domain.FeatureFlag{ID: "f1", Enabled: true, OrgPercentage: 100}
		s.mockRepo.EXPECT().GetByName(ctx, "flag1").Return(flag, nil)
		s.mockRepo.EXPECT().ExistsFeatureFlagOrg(ctx, "f1", "org1").Return(false, nil)
		// act
		enabled, err := s.sut.IsFeatureEnabled(ctx, "flag1", "org1")
		// assert
		assert.Nil(t, err)
		assert.True(t, enabled)
	})

	t.Run("return false when not in allowlist and percentage is 0", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		flag := &domain.FeatureFlag{ID: "f1", Enabled: true, OrgPercentage: 0}
		s.mockRepo.EXPECT().GetByName(ctx, "flag1").Return(flag, nil)
		s.mockRepo.EXPECT().ExistsFeatureFlagOrg(ctx, "f1", "org1").Return(false, nil)
		// act
		enabled, err := s.sut.IsFeatureEnabled(ctx, "flag1", "org1")
		// assert
		assert.Nil(t, err)
		assert.False(t, enabled)
	})
}
