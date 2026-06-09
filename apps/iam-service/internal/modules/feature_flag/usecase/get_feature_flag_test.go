package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	ffdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/repository/db"
	mockdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/repository/mock"
	"go.uber.org/mock/gomock"
)

func TestQuery_GetFeatureFlag(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *query
		mockQ *mockdb.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mq := mockdb.NewMockQuerier(ctrl)
		return &testSuite{sut: &query{q: mq}, mockQ: mq}
	}

	t.Run("return error when query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetFeatureFlagByID(ctx, gomock.Any(), ffdb.GetFeatureFlagByIDParams{ID: "f1"}).Return(nil, errors.New("db error"))
		_, err := s.sut.GetFeatureFlag(ctx, "f1")
		assert.Error(t, err)
	})

	t.Run("return not found error when row is nil", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetFeatureFlagByID(ctx, gomock.Any(), ffdb.GetFeatureFlagByIDParams{ID: "f1"}).Return(nil, nil)
		_, err := s.sut.GetFeatureFlag(ctx, "f1")
		assert.Error(t, err)
	})

	t.Run("return feature flag when found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		row := &ffdb.FeatureFlag{ID: "f1", Name: "my-flag"}
		s.mockQ.EXPECT().GetFeatureFlagByID(ctx, gomock.Any(), ffdb.GetFeatureFlagByIDParams{ID: "f1"}).Return(row, nil)
		out, err := s.sut.GetFeatureFlag(ctx, "f1")
		assert.Nil(t, err)
		assert.Equal(t, "f1", out.ID)
		assert.Equal(t, "my-flag", out.Name)
	})
}
