package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	mock_feature_flag_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/domain/mock"
	"go.uber.org/mock/gomock"
)

func TestQuery_GetFeatureFlagOrgIDs(t *testing.T) {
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

	t.Run("return error when repo fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		repoErr := errors.New("db error")
		s.mockRepo.EXPECT().ListOrgsByFlagID(ctx, "f1").Return(nil, repoErr)
		// act
		_, err := s.sut.GetFeatureFlagOrgIDs(ctx, "f1")
		// assert
		assert.ErrorIs(t, err, repoErr)
	})

	t.Run("return org IDs when found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		orgIDs := []string{"org1", "org2"}
		s.mockRepo.EXPECT().ListOrgsByFlagID(ctx, "f1").Return(orgIDs, nil)
		// act
		out, err := s.sut.GetFeatureFlagOrgIDs(ctx, "f1")
		// assert
		assert.Nil(t, err)
		assert.Equal(t, orgIDs, out)
	})
}
