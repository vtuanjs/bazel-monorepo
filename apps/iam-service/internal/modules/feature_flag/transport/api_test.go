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
	ffdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/repository/db"
	mock_ff_repo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/repository/mock"
	"github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/usecase"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
	iamv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/iam/v1"
)

// The handler runs on the real usecases; only the repository and querier are
// mocked. ctx carries a stub tx so usecases that open WithTx run inline
// without a pool.

type testSuite struct {
	sut      *Handler
	mockRepo *mock_ff_domain.MockFeatureFlagRepository
	mockQ    *mock_ff_repo.MockQuerier
}

func newSuite(ctrl *gomock.Controller) *testSuite {
	repo := mock_ff_domain.NewMockFeatureFlagRepository(ctrl)
	q := mock_ff_repo.NewMockQuerier(ctrl)
	h := NewHandler(usecase.NewCommand(nil, repo), usecase.NewQuery(nil, q))
	return &testSuite{sut: h, mockRepo: repo, mockQ: q}
}

func newCtx(t *testing.T) context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	t.Cleanup(cancel)
	return testutil.StubTxCtx(ctx)
}

func errFlagNotFound() error {
	return errs.NewNotFoundError("FEATURE_FLAG_NOT_FOUND", "feature flag not found", nil)
}

func flagIDParams(id string) ffdb.ListOrgsByFlagIDParams {
	return ffdb.ListOrgsByFlagIDParams{FeatureFlagID: id}
}

func TestFFHandler_UpdateFeatureFlag(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.UpdateFeatureFlagRequest{Id: "ff-1", Enabled: true, OrgIds: []string{"org-1"}})

	t.Run("return not found when flag does not exist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRepo.EXPECT().RetryUpdateFeatureFlag(gomock.Any(), "ff-1", gomock.Any()).Return(nil, errFlagNotFound())
		// act
		resp, err := s.sut.UpdateFeatureFlag(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	})

	t.Run("return internal error when reading org ids fails", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		flag := &domain.FeatureFlag{ID: "ff-1", Name: "new-ui", Enabled: true, CreatedAt: time.Now()}
		s.mockRepo.EXPECT().RetryUpdateFeatureFlag(gomock.Any(), "ff-1", gomock.Any()).Return(flag, nil)
		s.mockRepo.EXPECT().ListOrgIDs(gomock.Any(), "ff-1").Return([]string{"org-1"}, nil)
		s.mockQ.EXPECT().ListOrgsByFlagID(gomock.Any(), gomock.Any(), flagIDParams("ff-1")).Return(nil, errors.New("db error"))
		// act
		resp, err := s.sut.UpdateFeatureFlag(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeInternal, connect.CodeOf(err))
	})

	t.Run("return flag with org ids when update succeeds", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		flag := &domain.FeatureFlag{ID: "ff-1", Name: "new-ui", Enabled: true, CreatedAt: time.Now()}
		s.mockRepo.EXPECT().RetryUpdateFeatureFlag(gomock.Any(), "ff-1", gomock.Any()).Return(flag, nil)
		s.mockRepo.EXPECT().ListOrgIDs(gomock.Any(), "ff-1").Return(nil, nil)
		s.mockRepo.EXPECT().AddOrgs(gomock.Any(), "ff-1", []string{"org-1"}, gomock.Any()).Return(nil)
		s.mockQ.EXPECT().ListOrgsByFlagID(gomock.Any(), gomock.Any(), flagIDParams("ff-1")).Return([]string{"org-1"}, nil)
		// act
		resp, err := s.sut.UpdateFeatureFlag(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "ff-1", resp.Msg.FeatureFlag.Id)
		assert.True(t, resp.Msg.FeatureFlag.Enabled)
		assert.Equal(t, []string{"org-1"}, resp.Msg.FeatureFlag.OrgIds)
	})
}

func TestFFHandler_GetFeatureFlag(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.GetFeatureFlagRequest{Id: "ff-1"})
	byID := ffdb.GetFeatureFlagByIDParams{ID: "ff-1"}

	t.Run("return not found when flag does not exist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().GetFeatureFlagByID(gomock.Any(), gomock.Any(), byID).Return(nil, nil)
		// act
		resp, err := s.sut.GetFeatureFlag(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	})

	t.Run("return internal error when reading org ids fails", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().GetFeatureFlagByID(gomock.Any(), gomock.Any(), byID).
			Return(&ffdb.FeatureFlag{ID: "ff-1", Name: "new-ui", CreatedAt: time.Now()}, nil)
		s.mockQ.EXPECT().ListOrgsByFlagID(gomock.Any(), gomock.Any(), flagIDParams("ff-1")).Return(nil, errors.New("db error"))
		// act
		resp, err := s.sut.GetFeatureFlag(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeInternal, connect.CodeOf(err))
	})

	t.Run("return flag with org ids when found", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		desc := "new UI"
		s.mockQ.EXPECT().GetFeatureFlagByID(gomock.Any(), gomock.Any(), byID).
			Return(&ffdb.FeatureFlag{ID: "ff-1", Name: "new-ui", Description: &desc, Enabled: true, CreatedAt: time.Now()}, nil)
		s.mockQ.EXPECT().ListOrgsByFlagID(gomock.Any(), gomock.Any(), flagIDParams("ff-1")).Return([]string{"org-1", "org-2"}, nil)
		// act
		resp, err := s.sut.GetFeatureFlag(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "ff-1", resp.Msg.FeatureFlag.Id)
		assert.Equal(t, "new UI", resp.Msg.FeatureFlag.Description)
		assert.Equal(t, []string{"org-1", "org-2"}, resp.Msg.FeatureFlag.OrgIds)
	})
}

func TestFFHandler_ListFeatureFlags(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.ListFeatureFlagsRequest{})

	t.Run("return internal error when listing fails", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().ListFeatureFlags(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		// act
		resp, err := s.sut.ListFeatureFlags(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeInternal, connect.CodeOf(err))
	})

	t.Run("return internal error when reading org ids for an item fails", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().ListFeatureFlags(gomock.Any(), gomock.Any(), gomock.Any()).
			Return([]ffdb.FeatureFlag{{ID: "ff-1", Name: "new-ui", CreatedAt: time.Now()}}, nil)
		s.mockQ.EXPECT().CountFeatureFlags(gomock.Any(), gomock.Any()).Return(int64(1), nil)
		s.mockQ.EXPECT().ListOrgsByFlagID(gomock.Any(), gomock.Any(), flagIDParams("ff-1")).Return(nil, errors.New("db error"))
		// act
		resp, err := s.sut.ListFeatureFlags(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeInternal, connect.CodeOf(err))
	})

	t.Run("return flags with org ids and pagination", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		now := time.Now()
		s.mockQ.EXPECT().ListFeatureFlags(gomock.Any(), gomock.Any(), gomock.Any()).
			Return([]ffdb.FeatureFlag{{ID: "ff-1", Name: "new-ui", CreatedAt: now}, {ID: "ff-2", Name: "dark-mode", CreatedAt: now}}, nil)
		s.mockQ.EXPECT().CountFeatureFlags(gomock.Any(), gomock.Any()).Return(int64(2), nil)
		s.mockQ.EXPECT().ListOrgsByFlagID(gomock.Any(), gomock.Any(), flagIDParams("ff-1")).Return([]string{"org-1"}, nil)
		s.mockQ.EXPECT().ListOrgsByFlagID(gomock.Any(), gomock.Any(), flagIDParams("ff-2")).Return([]string{}, nil)
		// act
		resp, err := s.sut.ListFeatureFlags(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Len(t, resp.Msg.FeatureFlags, 2)
		assert.Equal(t, "ff-1", resp.Msg.FeatureFlags[0].Id)
		assert.Equal(t, []string{"org-1"}, resp.Msg.FeatureFlags[0].OrgIds)
		assert.EqualValues(t, 2, resp.Msg.Pagination.GetTotal())
	})
}

func TestFFHandler_ListOrgs(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.ListOrgsRequest{FeatureFlagId: "ff-1"})

	t.Run("return internal error when listing fails", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().ListOrgsForFeatureFlag(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		// act
		resp, err := s.sut.ListOrgs(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeInternal, connect.CodeOf(err))
	})

	t.Run("return orgs with selection state", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().ListOrgsForFeatureFlag(gomock.Any(), gomock.Any(), gomock.Any()).
			Return([]ffdb.ListOrgsForFeatureFlagRow{{ID: "org-1", Name: "Alpha", Selected: true}, {ID: "org-2", Name: "Beta"}}, nil)
		s.mockQ.EXPECT().CountOrgs(gomock.Any(), gomock.Any()).Return(int64(2), nil)
		// act
		resp, err := s.sut.ListOrgs(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Len(t, resp.Msg.Orgs, 2)
		assert.Equal(t, "org-1", resp.Msg.Orgs[0].Id)
		assert.True(t, resp.Msg.Orgs[0].Selected)
		assert.False(t, resp.Msg.Orgs[1].Selected)
	})
}

func TestFFHandler_AddFeatureFlagOrgs(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.AddFeatureFlagOrgsRequest{FeatureFlagId: "ff-1", OrgIds: []string{"org-1"}})

	t.Run("return internal error when adding orgs fails", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRepo.EXPECT().AddOrgs(gomock.Any(), "ff-1", []string{"org-1"}, gomock.Any()).Return(errors.New("db error"))
		// act
		resp, err := s.sut.AddFeatureFlagOrgs(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeInternal, connect.CodeOf(err))
	})

	t.Run("return internal error when reading org ids fails", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRepo.EXPECT().AddOrgs(gomock.Any(), "ff-1", []string{"org-1"}, gomock.Any()).Return(nil)
		s.mockRepo.EXPECT().GetFeatureFlagByID(gomock.Any(), "ff-1").
			Return(&domain.FeatureFlag{ID: "ff-1", Name: "new-ui", CreatedAt: time.Now()}, nil)
		s.mockQ.EXPECT().ListOrgsByFlagID(gomock.Any(), gomock.Any(), flagIDParams("ff-1")).Return(nil, errors.New("db error"))
		// act
		resp, err := s.sut.AddFeatureFlagOrgs(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeInternal, connect.CodeOf(err))
	})

	t.Run("return flag with org ids when orgs are added", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRepo.EXPECT().AddOrgs(gomock.Any(), "ff-1", []string{"org-1"}, gomock.Any()).Return(nil)
		s.mockRepo.EXPECT().GetFeatureFlagByID(gomock.Any(), "ff-1").
			Return(&domain.FeatureFlag{ID: "ff-1", Name: "new-ui", CreatedAt: time.Now()}, nil)
		s.mockQ.EXPECT().ListOrgsByFlagID(gomock.Any(), gomock.Any(), flagIDParams("ff-1")).Return([]string{"org-1"}, nil)
		// act
		resp, err := s.sut.AddFeatureFlagOrgs(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "ff-1", resp.Msg.FeatureFlag.Id)
		assert.Equal(t, []string{"org-1"}, resp.Msg.FeatureFlag.OrgIds)
	})
}

func TestFFHandler_RemoveFeatureFlagOrgs(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.RemoveFeatureFlagOrgsRequest{FeatureFlagId: "ff-1", OrgIds: []string{"org-1"}})

	t.Run("return not found when flag does not exist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRepo.EXPECT().RemoveOrgs(gomock.Any(), "ff-1", []string{"org-1"}).Return(nil)
		s.mockRepo.EXPECT().GetFeatureFlagByID(gomock.Any(), "ff-1").Return(nil, errFlagNotFound())
		// act
		resp, err := s.sut.RemoveFeatureFlagOrgs(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	})

	t.Run("return internal error when reading org ids fails", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRepo.EXPECT().RemoveOrgs(gomock.Any(), "ff-1", []string{"org-1"}).Return(nil)
		s.mockRepo.EXPECT().GetFeatureFlagByID(gomock.Any(), "ff-1").
			Return(&domain.FeatureFlag{ID: "ff-1", Name: "new-ui", CreatedAt: time.Now()}, nil)
		s.mockQ.EXPECT().ListOrgsByFlagID(gomock.Any(), gomock.Any(), flagIDParams("ff-1")).Return(nil, errors.New("db error"))
		// act
		resp, err := s.sut.RemoveFeatureFlagOrgs(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeInternal, connect.CodeOf(err))
	})

	t.Run("return flag when orgs are removed", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRepo.EXPECT().RemoveOrgs(gomock.Any(), "ff-1", []string{"org-1"}).Return(nil)
		s.mockRepo.EXPECT().GetFeatureFlagByID(gomock.Any(), "ff-1").
			Return(&domain.FeatureFlag{ID: "ff-1", Name: "new-ui", CreatedAt: time.Now()}, nil)
		s.mockQ.EXPECT().ListOrgsByFlagID(gomock.Any(), gomock.Any(), flagIDParams("ff-1")).Return([]string{}, nil)
		// act
		resp, err := s.sut.RemoveFeatureFlagOrgs(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "ff-1", resp.Msg.FeatureFlag.Id)
		assert.Empty(t, resp.Msg.FeatureFlag.OrgIds)
	})
}

func TestFFHandler_IsFeatureEnabled(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	byName := ffdb.GetFeatureFlagByNameParams{Name: "new-ui"}
	liveFlag := &ffdb.FeatureFlag{ID: "ff-1", Name: "new-ui", Enabled: true}

	t.Run("return internal error when flag lookup fails", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().GetFeatureFlagByName(gomock.Any(), gomock.Any(), byName).Return(nil, errors.New("db error"))
		// act
		resp, err := s.sut.IsFeatureEnabled(ctx, connect.NewRequest(&iamv1.IsFeatureEnabledRequest{Name: "new-ui", OrgId: "org-1"}))
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeInternal, connect.CodeOf(err))
	})

	t.Run("return enabled=true when org is on the allowlist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().GetFeatureFlagByName(gomock.Any(), gomock.Any(), byName).Return(liveFlag, nil)
		s.mockQ.EXPECT().ExistsFeatureFlagOrg(gomock.Any(), gomock.Any(), ffdb.ExistsFeatureFlagOrgParams{FeatureFlagID: "ff-1", OrgID: "org-1"}).
			Return(true, nil)
		// act
		resp, err := s.sut.IsFeatureEnabled(ctx, connect.NewRequest(&iamv1.IsFeatureEnabledRequest{Name: "new-ui", OrgId: "org-1"}))
		// assert
		assert.NoError(t, err)
		assert.True(t, resp.Msg.Enabled)
	})

	t.Run("return enabled=false when org is not on the allowlist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().GetFeatureFlagByName(gomock.Any(), gomock.Any(), byName).Return(liveFlag, nil)
		s.mockQ.EXPECT().ExistsFeatureFlagOrg(gomock.Any(), gomock.Any(), ffdb.ExistsFeatureFlagOrgParams{FeatureFlagID: "ff-1", OrgID: "org-2"}).
			Return(false, nil)
		// act
		resp, err := s.sut.IsFeatureEnabled(ctx, connect.NewRequest(&iamv1.IsFeatureEnabledRequest{Name: "new-ui", OrgId: "org-2"}))
		// assert
		assert.NoError(t, err)
		assert.False(t, resp.Msg.Enabled)
	})
}

func TestFFHandler_GetAllOrgsForFlag(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.GetAllOrgsForFlagRequest{FeatureFlagId: "ff-1"})
	params := ffdb.GetOrgsForFlagParams{FeatureFlagID: "ff-1"}

	t.Run("return internal error when listing fails", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().GetOrgsForFlag(gomock.Any(), gomock.Any(), params).Return(nil, errors.New("db error"))
		// act
		resp, err := s.sut.GetAllOrgsForFlag(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeInternal, connect.CodeOf(err))
	})

	t.Run("return orgs linked to the flag", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().GetOrgsForFlag(gomock.Any(), gomock.Any(), params).
			Return([]ffdb.GetOrgsForFlagRow{{ID: "org-1", Name: "Alpha"}}, nil)
		// act
		resp, err := s.sut.GetAllOrgsForFlag(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Len(t, resp.Msg.Orgs, 1)
		assert.Equal(t, "org-1", resp.Msg.Orgs[0].Id)
		assert.Equal(t, "Alpha", resp.Msg.Orgs[0].Name)
	})
}
