package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
	ocdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/repository/db"
	mock_oc_repo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/repository/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestOcRepo_GetConfigKeyByName(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *ocRepo
		mockQ *mock_oc_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		q := mock_oc_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &ocRepo{db: nil, q: q}, mockQ: q}
	}

	t.Run("return error when querier fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetConfigKeyByName(ctx, gomock.Any(), ocdb.GetConfigKeyByNameParams{Name: "feature_x"}).
			Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.GetConfigKeyByName(ctx, "feature_x")
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return not found when row is nil", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetConfigKeyByName(ctx, gomock.Any(), ocdb.GetConfigKeyByNameParams{Name: "feature_x"}).
			Return(nil, nil)
		// act
		out, err := s.sut.GetConfigKeyByName(ctx, "feature_x")
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return config key on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		row := &ocdb.GetConfigKeyByNameRow{ID: "key-1", Name: "feature_x", ValueType: "boolean"}
		s.mockQ.EXPECT().GetConfigKeyByName(ctx, gomock.Any(), ocdb.GetConfigKeyByNameParams{Name: "feature_x"}).
			Return(row, nil)
		// act
		out, err := s.sut.GetConfigKeyByName(ctx, "feature_x")
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "key-1", out.ID)
		assert.Equal(t, "feature_x", out.Name)
		assert.Equal(t, "boolean", out.ValueType)
	})
}

func TestOcRepo_GetOrgConfigByKeyName(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *ocRepo
		mockQ *mock_oc_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		q := mock_oc_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &ocRepo{db: nil, q: q}, mockQ: q}
	}

	t.Run("return error when querier fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetOrgConfigByKeyName(ctx, gomock.Any(), ocdb.GetOrgConfigByKeyNameParams{OrgID: "org-1", Name: "feature_x"}).
			Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.GetOrgConfigByKeyName(ctx, "org-1", "feature_x")
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return not found when row is nil", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetOrgConfigByKeyName(ctx, gomock.Any(), ocdb.GetOrgConfigByKeyNameParams{OrgID: "org-1", Name: "feature_x"}).
			Return(nil, nil)
		// act
		out, err := s.sut.GetOrgConfigByKeyName(ctx, "org-1", "feature_x")
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return org config on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		row := &ocdb.GetOrgConfigByKeyNameRow{ID: "cfg-1", OrgID: "org-1", KeyID: "key-1", Value: "true", KeyName: "feature_x", CreatedAt: now}
		s.mockQ.EXPECT().GetOrgConfigByKeyName(ctx, gomock.Any(), ocdb.GetOrgConfigByKeyNameParams{OrgID: "org-1", Name: "feature_x"}).
			Return(row, nil)
		// act
		out, err := s.sut.GetOrgConfigByKeyName(ctx, "org-1", "feature_x")
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "cfg-1", out.ID)
		assert.Equal(t, "org-1", out.OrgID)
		assert.Equal(t, "true", out.Value)
		assert.Equal(t, "feature_x", out.KeyName)
	})
}

func TestOcRepo_GetOrgConfigByID(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *ocRepo
		mockQ *mock_oc_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		q := mock_oc_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &ocRepo{db: nil, q: q}, mockQ: q}
	}

	t.Run("return error when querier fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetOrgConfigByID(ctx, gomock.Any(), ocdb.GetOrgConfigByIDParams{ID: "cfg-1"}).
			Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.GetOrgConfigByID(ctx, "cfg-1")
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return not found when row is nil", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetOrgConfigByID(ctx, gomock.Any(), ocdb.GetOrgConfigByIDParams{ID: "cfg-1"}).
			Return(nil, nil)
		// act
		out, err := s.sut.GetOrgConfigByID(ctx, "cfg-1")
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return org config on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		row := &ocdb.OrgConfig{ID: "cfg-1", OrgID: "org-1", KeyID: "key-1", Value: "true", CreatedAt: now}
		s.mockQ.EXPECT().GetOrgConfigByID(ctx, gomock.Any(), ocdb.GetOrgConfigByIDParams{ID: "cfg-1"}).
			Return(row, nil)
		// act
		out, err := s.sut.GetOrgConfigByID(ctx, "cfg-1")
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "cfg-1", out.ID)
		assert.Equal(t, "org-1", out.OrgID)
		assert.Equal(t, "true", out.Value)
	})
}

func TestOcRepo_SaveOrgConfig(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *ocRepo
		mockQ *mock_oc_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		q := mock_oc_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &ocRepo{db: nil, q: q}, mockQ: q}
	}

	t.Run("return error when querier fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().SaveOrgConfig(ctx, gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.SaveOrgConfig(ctx, domain.OrgConfig{OrgID: "org-1", KeyID: "key-1", KeyName: "feature_x", Value: "true"})
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return not found when row is nil", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().SaveOrgConfig(ctx, gomock.Any(), gomock.Any()).Return(nil, nil)
		// act
		out, err := s.sut.SaveOrgConfig(ctx, domain.OrgConfig{OrgID: "org-1", KeyID: "key-1", KeyName: "feature_x", Value: "true"})
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return org config on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		row := &ocdb.OrgConfig{ID: "cfg-1", OrgID: "org-1", KeyID: "key-1", Value: "true", CreatedAt: now}
		s.mockQ.EXPECT().SaveOrgConfig(ctx, gomock.Any(), gomock.Any()).Return(row, nil)
		// act
		out, err := s.sut.SaveOrgConfig(ctx, domain.OrgConfig{OrgID: "org-1", KeyID: "key-1", KeyName: "feature_x", Value: "true"})
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "cfg-1", out.ID)
		assert.Equal(t, "true", out.Value)
		assert.Equal(t, "feature_x", out.KeyName)
	})
}
