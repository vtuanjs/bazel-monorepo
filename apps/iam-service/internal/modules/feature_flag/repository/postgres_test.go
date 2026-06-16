package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	ffdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/repository/db"
	mock_ff_repo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/repository/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestFfRepo_GetFeatureFlagByID(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *ffRepo
		mockQ *mock_ff_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		q := mock_ff_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &ffRepo{db: nil, q: q}, mockQ: q}
	}

	t.Run("return error when querier fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetFeatureFlagByID(ctx, gomock.Any(), ffdb.GetFeatureFlagByIDParams{ID: "ff-1"}).
			Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.GetFeatureFlagByID(ctx, "ff-1")
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return not found when row is nil", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetFeatureFlagByID(ctx, gomock.Any(), ffdb.GetFeatureFlagByIDParams{ID: "ff-1"}).
			Return(nil, nil)
		// act
		out, err := s.sut.GetFeatureFlagByID(ctx, "ff-1")
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return feature flag on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		row := &ffdb.FeatureFlag{ID: "ff-1", Name: "new-ui", Enabled: true, Inverse: true, CreatedAt: now}
		s.mockQ.EXPECT().GetFeatureFlagByID(ctx, gomock.Any(), ffdb.GetFeatureFlagByIDParams{ID: "ff-1"}).
			Return(row, nil)
		// act
		out, err := s.sut.GetFeatureFlagByID(ctx, "ff-1")
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "ff-1", out.ID)
		assert.Equal(t, "new-ui", out.Name)
		assert.True(t, out.Enabled)
		assert.True(t, out.Inverse)
	})
}

func TestFfRepo_ListOrgIDs(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *ffRepo
		mockQ *mock_ff_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		q := mock_ff_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &ffRepo{db: nil, q: q}, mockQ: q}
	}

	t.Run("return error when querier fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().ListOrgsByFlagID(ctx, gomock.Any(), ffdb.ListOrgsByFlagIDParams{FeatureFlagID: "ff-1"}).
			Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.ListOrgIDs(ctx, "ff-1")
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return org ids on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().ListOrgsByFlagID(ctx, gomock.Any(), ffdb.ListOrgsByFlagIDParams{FeatureFlagID: "ff-1"}).
			Return([]string{"org-1", "org-2"}, nil)
		// act
		out, err := s.sut.ListOrgIDs(ctx, "ff-1")
		// assert
		assert.NoError(t, err)
		assert.Equal(t, []string{"org-1", "org-2"}, out)
	})
}

func TestFfRepo_AddOrgs(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *ffRepo
		mockQ *mock_ff_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		q := mock_ff_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &ffRepo{db: nil, q: q}, mockQ: q}
	}

	t.Run("return error when querier fails on first org", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().InsertFeatureFlagOrg(ctx, gomock.Any(), gomock.Any()).Return(errors.New("db error"))
		// act
		err := s.sut.AddOrgs(ctx, "ff-1", []string{"org-1", "org-2"}, "actor-1")
		// assert
		assert.Error(t, err)
	})

	t.Run("return nil when all orgs added", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().InsertFeatureFlagOrg(ctx, gomock.Any(), gomock.Any()).Return(nil).Times(2)
		// act
		err := s.sut.AddOrgs(ctx, "ff-1", []string{"org-1", "org-2"}, "actor-1")
		// assert
		assert.NoError(t, err)
	})
}

func TestFfRepo_RemoveOrgs(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *ffRepo
		mockQ *mock_ff_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		q := mock_ff_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &ffRepo{db: nil, q: q}, mockQ: q}
	}

	t.Run("return error when querier fails on first org", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().DeleteFeatureFlagOrg(ctx, gomock.Any(), gomock.Any()).Return(errors.New("db error"))
		// act
		err := s.sut.RemoveOrgs(ctx, "ff-1", []string{"org-1"})
		// assert
		assert.Error(t, err)
	})

	t.Run("return nil when all orgs removed", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().DeleteFeatureFlagOrg(ctx, gomock.Any(), gomock.Any()).Return(nil).Times(2)
		// act
		err := s.sut.RemoveOrgs(ctx, "ff-1", []string{"org-1", "org-2"})
		// assert
		assert.NoError(t, err)
	})
}
