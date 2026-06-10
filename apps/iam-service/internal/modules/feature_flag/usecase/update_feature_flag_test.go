package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	mock_feature_flag_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/domain/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"go.uber.org/mock/gomock"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/domain"
)

func TestCommand_UpdateFeatureFlag(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", []string{}, "")

	type testSuite struct {
		sut      *command
		mockRepo *mock_feature_flag_domain.MockFeatureFlagRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_feature_flag_domain.NewMockFeatureFlagRepository(ctrl)
		return &testSuite{
			sut:      &command{repo: mockRepo},
			mockRepo: mockRepo,
		}
	}

	t.Run("return error when GetFeatureFlagByIDForCmd fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		repoErr := errors.New("db error")
		in := domain.UpdateFeatureFlagInput{ID: "f1", Enabled: true}
		s.mockRepo.EXPECT().GetFeatureFlagByIDForCmd(ctx, "f1").Return(nil, repoErr)
		// act
		_, err := s.sut.UpdateFeatureFlag(ctx, in)
		// assert
		assert.ErrorIs(t, err, repoErr)
	})

	t.Run("return error when SaveFeatureFlag fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		repoErr := errors.New("db error")
		in := domain.UpdateFeatureFlagInput{ID: "f1", Enabled: true, OrgPercentage: 50}
		existing := &domain.FeatureFlag{ID: "f1", Name: "my-flag"}
		s.mockRepo.EXPECT().GetFeatureFlagByIDForCmd(ctx, "f1").Return(existing, nil)
		s.mockRepo.EXPECT().SaveFeatureFlag(ctx, gomock.Any()).Return(nil, repoErr)
		// act
		_, err := s.sut.UpdateFeatureFlag(ctx, in)
		// assert
		assert.ErrorIs(t, err, repoErr)
	})

	t.Run("return updated flag with actor set as UpdatedByID when update succeeds", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.UpdateFeatureFlagInput{ID: "f1", Enabled: true, OrgPercentage: 50}
		existing := &domain.FeatureFlag{ID: "f1", Name: "my-flag"}
		saved := &domain.FeatureFlag{ID: "f1", Name: "my-flag", Enabled: true}
		s.mockRepo.EXPECT().GetFeatureFlagByIDForCmd(ctx, "f1").Return(existing, nil)
		s.mockRepo.EXPECT().SaveFeatureFlag(ctx, gomock.Any()).DoAndReturn(
			func(_ context.Context, ff *domain.FeatureFlag) (*domain.FeatureFlag, error) {
				assert.Equal(t, "actor-1", *ff.UpdatedByID)
				assert.Equal(t, true, ff.Enabled)
				assert.Equal(t, int16(50), ff.OrgPercentage)
				return saved, nil
			},
		)
		// act
		out, err := s.sut.UpdateFeatureFlag(ctx, in)
		// assert
		assert.Nil(t, err)
		assert.Equal(t, saved, out)
	})
}
