package transport

import (
	"context"
	"errors"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/domain"
	mock_ff_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/domain/mock"
	iamv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/iam/v1"
)

func TestFFHandler_UpdateFeatureFlag(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_ff_domain.MockFeatureFlagCommandPort
		mockQry *mock_ff_domain.MockFeatureFlagQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_ff_domain.NewMockFeatureFlagCommandPort(ctrl)
		qry := mock_ff_domain.NewMockFeatureFlagQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when command fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockCmd.EXPECT().UpdateFeatureFlag(ctx, gomock.Any()).Return(nil, errors.New("not found"))
		// act
		resp, err := s.sut.UpdateFeatureFlag(ctx, connect.NewRequest(&iamv1.UpdateFeatureFlagRequest{Id: "ff-1", Enabled: true}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return error when GetFeatureFlagOrgIDs fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		flag := &domain.FeatureFlag{ID: "ff-1", Name: "new-ui", Enabled: true, CreatedAt: now}
		s.mockCmd.EXPECT().UpdateFeatureFlag(ctx, gomock.Any()).Return(flag, nil)
		s.mockQry.EXPECT().GetFeatureFlagOrgIDs(ctx, "ff-1").Return(nil, errors.New("db error"))
		// act
		resp, err := s.sut.UpdateFeatureFlag(ctx, connect.NewRequest(&iamv1.UpdateFeatureFlagRequest{Id: "ff-1", Enabled: true}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return flag on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		flag := &domain.FeatureFlag{ID: "ff-1", Name: "new-ui", Enabled: true, CreatedAt: now}
		s.mockCmd.EXPECT().UpdateFeatureFlag(ctx, gomock.Any()).Return(flag, nil)
		s.mockQry.EXPECT().GetFeatureFlagOrgIDs(ctx, "ff-1").Return([]string{"org-1"}, nil)
		// act
		resp, err := s.sut.UpdateFeatureFlag(ctx, connect.NewRequest(&iamv1.UpdateFeatureFlagRequest{Id: "ff-1", Enabled: true}))
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "ff-1", resp.Msg.FeatureFlag.Id)
		assert.True(t, resp.Msg.FeatureFlag.Enabled)
		assert.Equal(t, []string{"org-1"}, resp.Msg.FeatureFlag.OrgIds)
	})
}

func TestFFHandler_GetFeatureFlag(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_ff_domain.MockFeatureFlagCommandPort
		mockQry *mock_ff_domain.MockFeatureFlagQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_ff_domain.NewMockFeatureFlagCommandPort(ctrl)
		qry := mock_ff_domain.NewMockFeatureFlagQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when GetFeatureFlag fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQry.EXPECT().GetFeatureFlag(ctx, "ff-1").Return(nil, errors.New("not found"))
		// act
		resp, err := s.sut.GetFeatureFlag(ctx, connect.NewRequest(&iamv1.GetFeatureFlagRequest{Id: "ff-1"}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return error when GetFeatureFlagOrgIDs fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		flag := &domain.FeatureFlag{ID: "ff-1", Name: "new-ui", CreatedAt: now}
		s.mockQry.EXPECT().GetFeatureFlag(ctx, "ff-1").Return(flag, nil)
		s.mockQry.EXPECT().GetFeatureFlagOrgIDs(ctx, "ff-1").Return(nil, errors.New("db error"))
		// act
		resp, err := s.sut.GetFeatureFlag(ctx, connect.NewRequest(&iamv1.GetFeatureFlagRequest{Id: "ff-1"}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return flag on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		flag := &domain.FeatureFlag{ID: "ff-1", Name: "new-ui", Enabled: true, CreatedAt: now}
		s.mockQry.EXPECT().GetFeatureFlag(ctx, "ff-1").Return(flag, nil)
		s.mockQry.EXPECT().GetFeatureFlagOrgIDs(ctx, "ff-1").Return([]string{"org-1", "org-2"}, nil)
		// act
		resp, err := s.sut.GetFeatureFlag(ctx, connect.NewRequest(&iamv1.GetFeatureFlagRequest{Id: "ff-1"}))
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "ff-1", resp.Msg.FeatureFlag.Id)
		assert.Len(t, resp.Msg.FeatureFlag.OrgIds, 2)
	})
}

func TestFFHandler_ListFeatureFlags(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_ff_domain.MockFeatureFlagCommandPort
		mockQry *mock_ff_domain.MockFeatureFlagQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_ff_domain.NewMockFeatureFlagCommandPort(ctrl)
		qry := mock_ff_domain.NewMockFeatureFlagQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when ListFeatureFlags fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQry.EXPECT().ListFeatureFlags(ctx, gomock.Any()).Return(nil, errors.New("db error"))
		// act
		resp, err := s.sut.ListFeatureFlags(ctx, connect.NewRequest(&iamv1.ListFeatureFlagsRequest{}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return error when GetFeatureFlagOrgIDs fails for an item", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		result := &domain.ListFeatureFlagsResult{
			Items: []domain.FeatureFlag{{ID: "ff-1", Name: "new-ui", CreatedAt: now}},
			Total: 1,
		}
		s.mockQry.EXPECT().ListFeatureFlags(ctx, gomock.Any()).Return(result, nil)
		s.mockQry.EXPECT().GetFeatureFlagOrgIDs(ctx, "ff-1").Return(nil, errors.New("db error"))
		// act
		resp, err := s.sut.ListFeatureFlags(ctx, connect.NewRequest(&iamv1.ListFeatureFlagsRequest{}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return flags on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		result := &domain.ListFeatureFlagsResult{
			Items: []domain.FeatureFlag{
				{ID: "ff-1", Name: "new-ui", CreatedAt: now},
				{ID: "ff-2", Name: "dark-mode", CreatedAt: now},
			},
			Total: 2,
		}
		s.mockQry.EXPECT().ListFeatureFlags(ctx, gomock.Any()).Return(result, nil)
		s.mockQry.EXPECT().GetFeatureFlagOrgIDs(ctx, "ff-1").Return([]string{"org-1"}, nil)
		s.mockQry.EXPECT().GetFeatureFlagOrgIDs(ctx, "ff-2").Return([]string{}, nil)
		// act
		resp, err := s.sut.ListFeatureFlags(ctx, connect.NewRequest(&iamv1.ListFeatureFlagsRequest{}))
		// assert
		assert.NoError(t, err)
		assert.Len(t, resp.Msg.FeatureFlags, 2)
		assert.Equal(t, "ff-1", resp.Msg.FeatureFlags[0].Id)
	})
}

func TestFFHandler_ListOrgs(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_ff_domain.MockFeatureFlagCommandPort
		mockQry *mock_ff_domain.MockFeatureFlagQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_ff_domain.NewMockFeatureFlagCommandPort(ctrl)
		qry := mock_ff_domain.NewMockFeatureFlagQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when ListOrgs fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQry.EXPECT().ListOrgs(ctx, gomock.Any()).Return(nil, errors.New("db error"))
		// act
		resp, err := s.sut.ListOrgs(ctx, connect.NewRequest(&iamv1.ListOrgsRequest{FeatureFlagId: "ff-1"}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return orgs on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		result := &domain.ListOrgsResult{
			Items: []domain.OrgOption{
				{ID: "org-1", Name: "Alpha", Selected: true},
				{ID: "org-2", Name: "Beta", Selected: false},
			},
			Total: 2,
		}
		s.mockQry.EXPECT().ListOrgs(ctx, gomock.Any()).Return(result, nil)
		// act
		resp, err := s.sut.ListOrgs(ctx, connect.NewRequest(&iamv1.ListOrgsRequest{FeatureFlagId: "ff-1"}))
		// assert
		assert.NoError(t, err)
		assert.Len(t, resp.Msg.Orgs, 2)
		assert.Equal(t, "org-1", resp.Msg.Orgs[0].Id)
		assert.True(t, resp.Msg.Orgs[0].Selected)
	})
}

func TestFFHandler_AddFeatureFlagOrgs(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_ff_domain.MockFeatureFlagCommandPort
		mockQry *mock_ff_domain.MockFeatureFlagQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_ff_domain.NewMockFeatureFlagCommandPort(ctrl)
		qry := mock_ff_domain.NewMockFeatureFlagQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when command fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockCmd.EXPECT().AddFeatureFlagOrgs(ctx, "ff-1", []string{"org-1"}).Return(nil, errors.New("not found"))
		// act
		resp, err := s.sut.AddFeatureFlagOrgs(ctx, connect.NewRequest(&iamv1.AddFeatureFlagOrgsRequest{FeatureFlagId: "ff-1", OrgIds: []string{"org-1"}}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return flag on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		flag := &domain.FeatureFlag{ID: "ff-1", Name: "new-ui", CreatedAt: now}
		s.mockCmd.EXPECT().AddFeatureFlagOrgs(ctx, "ff-1", []string{"org-1"}).Return(flag, nil)
		s.mockQry.EXPECT().GetFeatureFlagOrgIDs(ctx, "ff-1").Return([]string{"org-1"}, nil)
		// act
		resp, err := s.sut.AddFeatureFlagOrgs(ctx, connect.NewRequest(&iamv1.AddFeatureFlagOrgsRequest{FeatureFlagId: "ff-1", OrgIds: []string{"org-1"}}))
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "ff-1", resp.Msg.FeatureFlag.Id)
		assert.Equal(t, []string{"org-1"}, resp.Msg.FeatureFlag.OrgIds)
	})
}

func TestFFHandler_RemoveFeatureFlagOrgs(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_ff_domain.MockFeatureFlagCommandPort
		mockQry *mock_ff_domain.MockFeatureFlagQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_ff_domain.NewMockFeatureFlagCommandPort(ctrl)
		qry := mock_ff_domain.NewMockFeatureFlagQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when command fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockCmd.EXPECT().RemoveFeatureFlagOrgs(ctx, "ff-1", []string{"org-1"}).Return(nil, errors.New("not found"))
		// act
		resp, err := s.sut.RemoveFeatureFlagOrgs(ctx, connect.NewRequest(&iamv1.RemoveFeatureFlagOrgsRequest{FeatureFlagId: "ff-1", OrgIds: []string{"org-1"}}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return flag on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		flag := &domain.FeatureFlag{ID: "ff-1", Name: "new-ui", CreatedAt: now}
		s.mockCmd.EXPECT().RemoveFeatureFlagOrgs(ctx, "ff-1", []string{"org-1"}).Return(flag, nil)
		s.mockQry.EXPECT().GetFeatureFlagOrgIDs(ctx, "ff-1").Return([]string{}, nil)
		// act
		resp, err := s.sut.RemoveFeatureFlagOrgs(ctx, connect.NewRequest(&iamv1.RemoveFeatureFlagOrgsRequest{FeatureFlagId: "ff-1", OrgIds: []string{"org-1"}}))
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "ff-1", resp.Msg.FeatureFlag.Id)
	})
}

func TestFFHandler_IsFeatureEnabled(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_ff_domain.MockFeatureFlagCommandPort
		mockQry *mock_ff_domain.MockFeatureFlagQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_ff_domain.NewMockFeatureFlagCommandPort(ctrl)
		qry := mock_ff_domain.NewMockFeatureFlagQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQry.EXPECT().IsFeatureEnabled(ctx, "new-ui", "org-1").Return(false, errors.New("not found"))
		// act
		resp, err := s.sut.IsFeatureEnabled(ctx, connect.NewRequest(&iamv1.IsFeatureEnabledRequest{Name: "new-ui", OrgId: "org-1"}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return enabled=true on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQry.EXPECT().IsFeatureEnabled(ctx, "new-ui", "org-1").Return(true, nil)
		// act
		resp, err := s.sut.IsFeatureEnabled(ctx, connect.NewRequest(&iamv1.IsFeatureEnabledRequest{Name: "new-ui", OrgId: "org-1"}))
		// assert
		assert.NoError(t, err)
		assert.True(t, resp.Msg.Enabled)
	})

	t.Run("return enabled=false on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQry.EXPECT().IsFeatureEnabled(ctx, "new-ui", "org-2").Return(false, nil)
		// act
		resp, err := s.sut.IsFeatureEnabled(ctx, connect.NewRequest(&iamv1.IsFeatureEnabledRequest{Name: "new-ui", OrgId: "org-2"}))
		// assert
		assert.NoError(t, err)
		assert.False(t, resp.Msg.Enabled)
	})
}
