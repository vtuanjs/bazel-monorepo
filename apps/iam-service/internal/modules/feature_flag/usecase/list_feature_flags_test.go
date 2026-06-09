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

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/domain"
)

func TestQuery_ListFeatureFlags(t *testing.T) {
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

	t.Run("return error when ListFeatureFlags fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().ListFeatureFlags(ctx, gomock.Any(), ffdb.ListFeatureFlagsParams{Limit: 10}).Return(nil, errors.New("db error"))
		_, err := s.sut.ListFeatureFlags(ctx, domain.ListFeatureFlagsInput{Limit: 10})
		assert.Error(t, err)
	})

	t.Run("return result when list succeeds", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		rows := []*ffdb.FeatureFlag{{ID: "f1"}}
		s.mockQ.EXPECT().ListFeatureFlags(ctx, gomock.Any(), ffdb.ListFeatureFlagsParams{Limit: 10}).Return(rows, nil)
		s.mockQ.EXPECT().CountFeatureFlags(ctx, gomock.Any()).Return(int64(1), nil)
		out, err := s.sut.ListFeatureFlags(ctx, domain.ListFeatureFlagsInput{Limit: 10})
		assert.Nil(t, err)
		assert.Equal(t, 1, out.Total)
		assert.Len(t, out.Items, 1)
	})
}
