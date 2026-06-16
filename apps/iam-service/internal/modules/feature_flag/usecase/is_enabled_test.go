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

func TestQuery_IsFeatureEnabled(t *testing.T) {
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

	t.Run("return false when flag not found (nil row)", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetFeatureFlagByName(ctx, gomock.Any(), ffdb.GetFeatureFlagByNameParams{Name: "flag1"}).Return(nil, nil)
		enabled, err := s.sut.IsFeatureEnabled(ctx, "flag1", "org1")
		assert.Nil(t, err)
		assert.False(t, enabled)
	})

	t.Run("return error when query returns unexpected error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetFeatureFlagByName(ctx, gomock.Any(), ffdb.GetFeatureFlagByNameParams{Name: "flag1"}).Return(nil, errors.New("db error"))
		enabled, err := s.sut.IsFeatureEnabled(ctx, "flag1", "org1")
		assert.Error(t, err)
		assert.False(t, enabled)
	})

	t.Run("return false when flag is deleted", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		row := &ffdb.FeatureFlag{ID: "f1", Enabled: true, DeletedAt: &now}
		s.mockQ.EXPECT().GetFeatureFlagByName(ctx, gomock.Any(), ffdb.GetFeatureFlagByNameParams{Name: "flag1"}).Return(row, nil)
		enabled, err := s.sut.IsFeatureEnabled(ctx, "flag1", "org1")
		assert.Nil(t, err)
		assert.False(t, enabled)
	})

	t.Run("return false when flag is disabled", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		row := &ffdb.FeatureFlag{ID: "f1", Enabled: false}
		s.mockQ.EXPECT().GetFeatureFlagByName(ctx, gomock.Any(), ffdb.GetFeatureFlagByNameParams{Name: "flag1"}).Return(row, nil)
		enabled, err := s.sut.IsFeatureEnabled(ctx, "flag1", "org1")
		assert.Nil(t, err)
		assert.False(t, enabled)
	})

	t.Run("return error when ExistsFeatureFlagOrg fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		row := &ffdb.FeatureFlag{ID: "f1", Enabled: true}
		s.mockQ.EXPECT().GetFeatureFlagByName(ctx, gomock.Any(), ffdb.GetFeatureFlagByNameParams{Name: "flag1"}).Return(row, nil)
		s.mockQ.EXPECT().ExistsFeatureFlagOrg(ctx, gomock.Any(), ffdb.ExistsFeatureFlagOrgParams{FeatureFlagID: "f1", OrgID: "org1"}).Return(false, errors.New("db error"))
		enabled, err := s.sut.IsFeatureEnabled(ctx, "flag1", "org1")
		assert.Error(t, err)
		assert.False(t, enabled)
	})

	t.Run("allowlist: return true when org is listed", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		row := &ffdb.FeatureFlag{ID: "f1", Enabled: true, Inverse: false}
		s.mockQ.EXPECT().GetFeatureFlagByName(ctx, gomock.Any(), ffdb.GetFeatureFlagByNameParams{Name: "flag1"}).Return(row, nil)
		s.mockQ.EXPECT().ExistsFeatureFlagOrg(ctx, gomock.Any(), ffdb.ExistsFeatureFlagOrgParams{FeatureFlagID: "f1", OrgID: "org1"}).Return(true, nil)
		enabled, err := s.sut.IsFeatureEnabled(ctx, "flag1", "org1")
		assert.Nil(t, err)
		assert.True(t, enabled)
	})

	t.Run("allowlist: return false when org is not listed", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		row := &ffdb.FeatureFlag{ID: "f1", Enabled: true, Inverse: false}
		s.mockQ.EXPECT().GetFeatureFlagByName(ctx, gomock.Any(), ffdb.GetFeatureFlagByNameParams{Name: "flag1"}).Return(row, nil)
		s.mockQ.EXPECT().ExistsFeatureFlagOrg(ctx, gomock.Any(), ffdb.ExistsFeatureFlagOrgParams{FeatureFlagID: "f1", OrgID: "org1"}).Return(false, nil)
		enabled, err := s.sut.IsFeatureEnabled(ctx, "flag1", "org1")
		assert.Nil(t, err)
		assert.False(t, enabled)
	})

	t.Run("denylist: return false when org is listed", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		row := &ffdb.FeatureFlag{ID: "f1", Enabled: true, Inverse: true}
		s.mockQ.EXPECT().GetFeatureFlagByName(ctx, gomock.Any(), ffdb.GetFeatureFlagByNameParams{Name: "flag1"}).Return(row, nil)
		s.mockQ.EXPECT().ExistsFeatureFlagOrg(ctx, gomock.Any(), ffdb.ExistsFeatureFlagOrgParams{FeatureFlagID: "f1", OrgID: "org1"}).Return(true, nil)
		enabled, err := s.sut.IsFeatureEnabled(ctx, "flag1", "org1")
		assert.Nil(t, err)
		assert.False(t, enabled)
	})

	t.Run("denylist: return true when org is not listed", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		row := &ffdb.FeatureFlag{ID: "f1", Enabled: true, Inverse: true}
		s.mockQ.EXPECT().GetFeatureFlagByName(ctx, gomock.Any(), ffdb.GetFeatureFlagByNameParams{Name: "flag1"}).Return(row, nil)
		s.mockQ.EXPECT().ExistsFeatureFlagOrg(ctx, gomock.Any(), ffdb.ExistsFeatureFlagOrgParams{FeatureFlagID: "f1", OrgID: "org1"}).Return(false, nil)
		enabled, err := s.sut.IsFeatureEnabled(ctx, "flag1", "org1")
		assert.Nil(t, err)
		assert.True(t, enabled)
	})
}
