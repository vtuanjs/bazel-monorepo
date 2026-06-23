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

func TestQuery_ListOrgs(t *testing.T) {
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

	t.Run("return error when ListOrgsForFeatureFlag fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().ListOrgsForFeatureFlag(ctx, gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		out, err := s.sut.ListOrgs(ctx, domain.ListOrgsInput{FeatureFlagID: "f1", Limit: 10})
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return error when CountOrgs fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().ListOrgsForFeatureFlag(ctx, gomock.Any(), gomock.Any()).Return([]ffdb.ListOrgsForFeatureFlagRow{}, nil)
		s.mockQ.EXPECT().CountOrgs(ctx, gomock.Any()).Return(int64(0), errors.New("db error"))
		out, err := s.sut.ListOrgs(ctx, domain.ListOrgsInput{FeatureFlagID: "f1", Limit: 10})
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("apply default limit when limit is zero", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().ListOrgsForFeatureFlag(ctx, gomock.Any(), ffdb.ListOrgsForFeatureFlagParams{FeatureFlagID: "f1", Limit: 50, Offset: 0}).
			Return([]ffdb.ListOrgsForFeatureFlagRow{}, nil)
		s.mockQ.EXPECT().CountOrgs(ctx, gomock.Any()).Return(int64(0), nil)
		out, err := s.sut.ListOrgs(ctx, domain.ListOrgsInput{FeatureFlagID: "f1", Limit: 0})
		assert.NoError(t, err)
		assert.Equal(t, 0, out.Total)
		assert.Empty(t, out.Items)
	})

	t.Run("return orgs with selected flag and total on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		rows := []ffdb.ListOrgsForFeatureFlagRow{
			{ID: "org-1", Name: "Alpha", Selected: true},
			{ID: "org-2", Name: "Beta", Selected: false},
		}
		s.mockQ.EXPECT().ListOrgsForFeatureFlag(ctx, gomock.Any(), ffdb.ListOrgsForFeatureFlagParams{FeatureFlagID: "f1", Limit: 10, Offset: 5}).
			Return(rows, nil)
		s.mockQ.EXPECT().CountOrgs(ctx, gomock.Any()).Return(int64(2), nil)
		out, err := s.sut.ListOrgs(ctx, domain.ListOrgsInput{FeatureFlagID: "f1", Offset: 5, Limit: 10})
		assert.NoError(t, err)
		assert.Equal(t, 2, out.Total)
		assert.Equal(t, []domain.OrgOption{
			{ID: "org-1", Name: "Alpha", Selected: true},
			{ID: "org-2", Name: "Beta", Selected: false},
		}, out.Items)
	})
}
