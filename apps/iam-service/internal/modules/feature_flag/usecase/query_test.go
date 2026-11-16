package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/domain"
	ffdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/repository/db"
	mockdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/repository/mock"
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

func TestQuery_GetFeatureFlagOrgIDs(t *testing.T) {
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
		s.mockQ.EXPECT().ListOrgsByFlagID(ctx, gomock.Any(), ffdb.ListOrgsByFlagIDParams{FeatureFlagID: "f1"}).Return(nil, errors.New("db error"))
		_, err := s.sut.GetFeatureFlagOrgIDs(ctx, "f1")
		assert.Error(t, err)
	})

	t.Run("return org IDs when found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		orgIDs := []string{"org1", "org2"}
		s.mockQ.EXPECT().ListOrgsByFlagID(ctx, gomock.Any(), ffdb.ListOrgsByFlagIDParams{FeatureFlagID: "f1"}).Return(orgIDs, nil)
		out, err := s.sut.GetFeatureFlagOrgIDs(ctx, "f1")
		assert.Nil(t, err)
		assert.Equal(t, orgIDs, out)
	})
}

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
		rows := []ffdb.FeatureFlag{{ID: "f1"}}
		s.mockQ.EXPECT().ListFeatureFlags(ctx, gomock.Any(), ffdb.ListFeatureFlagsParams{Limit: 10}).Return(rows, nil)
		s.mockQ.EXPECT().CountFeatureFlags(ctx, gomock.Any()).Return(int64(1), nil)
		out, err := s.sut.ListFeatureFlags(ctx, domain.ListFeatureFlagsInput{Limit: 10})
		assert.Nil(t, err)
		assert.Equal(t, 1, out.Total)
		assert.Len(t, out.Items, 1)
	})
}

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
