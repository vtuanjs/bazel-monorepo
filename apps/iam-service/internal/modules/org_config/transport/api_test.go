package transport

import (
	"context"
	"errors"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
	mock_org_config_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain/mock"
	ocdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/repository/db"
	mock_org_config_repo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/repository/mock"
	"github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/usecase"
	iamv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/iam/v1"
)

// The handler runs on the real usecases; only the repository and querier are
// mocked.

type testSuite struct {
	sut      *Handler
	mockRepo *mock_org_config_domain.MockOrgConfigRepository
	mockQ    *mock_org_config_repo.MockQuerier
}

func newSuite(ctrl *gomock.Controller) *testSuite {
	repo := mock_org_config_domain.NewMockOrgConfigRepository(ctrl)
	q := mock_org_config_repo.NewMockQuerier(ctrl)
	h := NewHandler(usecase.NewCommand(nil, q, repo), usecase.NewQuery(nil, q))
	return &testSuite{sut: h, mockRepo: repo, mockQ: q}
}

func newCtx(t *testing.T) context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func strPtr(s string) *string { return &s }

func TestOrgConfigHandler_SetOrgConfig(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.SetOrgConfigRequest{OrgId: "org-1", KeyId: "THEME", Value: "dark"})
	byName := ocdb.GetConfigKeyByNameParams{Name: "THEME"}

	t.Run("return not found when config key does not exist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().GetConfigKeyByName(gomock.Any(), gomock.Any(), byName).Return(nil, nil)
		// act
		resp, err := s.sut.SetOrgConfig(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	})

	t.Run("return internal error when saving fails", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().GetConfigKeyByName(gomock.Any(), gomock.Any(), byName).
			Return(&ocdb.GetConfigKeyByNameRow{ID: "key-1", Name: "THEME"}, nil)
		s.mockRepo.EXPECT().SaveOrgConfig(gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		// act
		resp, err := s.sut.SetOrgConfig(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeInternal, connect.CodeOf(err))
	})

	t.Run("return config when saved", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().GetConfigKeyByName(gomock.Any(), gomock.Any(), byName).
			Return(&ocdb.GetConfigKeyByNameRow{ID: "key-1", Name: "THEME"}, nil)
		s.mockRepo.EXPECT().SaveOrgConfig(gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ context.Context, cfg domain.OrgConfig) (*domain.OrgConfig, error) {
				cfg.ID = "cfg-1"
				cfg.CreatedAt = time.Now()
				return &cfg, nil
			})
		// act
		resp, err := s.sut.SetOrgConfig(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "cfg-1", resp.Msg.Config.Id)
		assert.Equal(t, "org-1", resp.Msg.Config.OrgId)
		assert.Equal(t, "key-1", resp.Msg.Config.KeyId)
		assert.Equal(t, "dark", resp.Msg.Config.Value)
	})
}

func TestOrgConfigHandler_DeleteOrgConfig(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.DeleteOrgConfigRequest{OrgId: "org-1", KeyId: "THEME"})
	byKeyName := ocdb.GetOrgConfigByKeyNameParams{OrgID: "org-1", Name: "THEME"}

	t.Run("return not found when org config does not exist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().GetOrgConfigByKeyName(gomock.Any(), gomock.Any(), byKeyName).Return(nil, nil)
		// act
		resp, err := s.sut.DeleteOrgConfig(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	})

	t.Run("return deleted config when soft delete succeeds", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().GetOrgConfigByKeyName(gomock.Any(), gomock.Any(), byKeyName).
			Return(&ocdb.GetOrgConfigByKeyNameRow{ID: "cfg-1", OrgID: "org-1", KeyID: "key-1", KeyName: "THEME"}, nil)
		s.mockRepo.EXPECT().RetryUpdateOrgConfig(gomock.Any(), "cfg-1", gomock.Any()).
			DoAndReturn(func(_ context.Context, _ string, mutateFn func(*domain.OrgConfig) error) (*domain.OrgConfig, error) {
				cfg := &domain.OrgConfig{ID: "cfg-1", OrgID: "org-1", KeyID: "key-1", Value: "dark", CreatedAt: time.Now()}
				return cfg, mutateFn(cfg)
			})
		// act
		resp, err := s.sut.DeleteOrgConfig(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "cfg-1", resp.Msg.Config.Id)
	})
}

func TestOrgConfigHandler_GetOrgConfig(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.GetOrgConfigRequest{OrgId: "org-1", KeyId: "THEME"})
	byKeyName := ocdb.GetOrgConfigByKeyNameParams{OrgID: "org-1", Name: "THEME"}

	t.Run("return not found when org config does not exist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().GetOrgConfigByKeyName(gomock.Any(), gomock.Any(), byKeyName).Return(nil, nil)
		// act
		resp, err := s.sut.GetOrgConfig(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	})

	t.Run("return config when found", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().GetOrgConfigByKeyName(gomock.Any(), gomock.Any(), byKeyName).
			Return(&ocdb.GetOrgConfigByKeyNameRow{ID: "cfg-1", OrgID: "org-1", KeyID: "key-1", KeyName: "THEME", Value: "dark", CreatedAt: time.Now()}, nil)
		// act
		resp, err := s.sut.GetOrgConfig(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "cfg-1", resp.Msg.Config.Id)
		assert.Equal(t, "key-1", resp.Msg.Config.KeyId)
		assert.Equal(t, "dark", resp.Msg.Config.Value)
	})
}

func TestOrgConfigHandler_ListOrgConfigs(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.ListOrgConfigsRequest{OrgId: strPtr("org-1")})

	t.Run("return internal error when listing fails", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().ListOrgConfigs(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		// act
		resp, err := s.sut.ListOrgConfigs(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeInternal, connect.CodeOf(err))
	})

	t.Run("return configs with pagination", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		now := time.Now()
		s.mockQ.EXPECT().ListOrgConfigs(gomock.Any(), gomock.Any(), gomock.Any()).Return([]ocdb.ListOrgConfigsRow{
			{ID: "cfg-1", OrgID: "org-1", KeyID: "key-1", Value: "dark", CreatedAt: now},
			{ID: "cfg-2", OrgID: "org-1", KeyID: "key-2", Value: "en", CreatedAt: now},
		}, nil)
		s.mockQ.EXPECT().CountOrgConfigs(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(2), nil)
		// act
		resp, err := s.sut.ListOrgConfigs(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Len(t, resp.Msg.Configs, 2)
		assert.Equal(t, "cfg-1", resp.Msg.Configs[0].Id)
		assert.EqualValues(t, 2, resp.Msg.Pagination.GetTotal())
	})
}

func TestOrgConfigHandler_ListConfigs(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.ListConfigsRequest{})

	t.Run("return internal error when listing fails", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().ListConfigKeys(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		// act
		resp, err := s.sut.ListConfigs(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeInternal, connect.CodeOf(err))
	})

	t.Run("return config keys with org config counts", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().ListConfigKeys(gomock.Any(), gomock.Any(), gomock.Any()).Return([]ocdb.ListConfigKeysRow{
			{ID: "key-1", Name: "THEME", Description: strPtr("UI theme"), TotalOrgConfigs: 3},
		}, nil)
		s.mockQ.EXPECT().CountConfigKeys(gomock.Any(), gomock.Any()).Return(int64(1), nil)
		// act
		resp, err := s.sut.ListConfigs(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Len(t, resp.Msg.Configs, 1)
		assert.Equal(t, "THEME", resp.Msg.Configs[0].Name)
		assert.Equal(t, "UI theme", resp.Msg.Configs[0].GetDescription())
		assert.EqualValues(t, 3, resp.Msg.Configs[0].TotalOrgConfigs)
	})
}

func TestOrgConfigHandler_GetConfig(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.GetConfigRequest{KeyId: "key-1"})
	byID := ocdb.GetConfigKeyByIDWithCountParams{ID: "key-1"}

	t.Run("return not found when config key does not exist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().GetConfigKeyByIDWithCount(gomock.Any(), gomock.Any(), byID).Return(nil, nil)
		// act
		resp, err := s.sut.GetConfig(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	})

	t.Run("return config key when found", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().GetConfigKeyByIDWithCount(gomock.Any(), gomock.Any(), byID).
			Return(&ocdb.GetConfigKeyByIDWithCountRow{ID: "key-1", Name: "THEME", TotalOrgConfigs: 2}, nil)
		// act
		resp, err := s.sut.GetConfig(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "key-1", resp.Msg.Config.Id)
		assert.Equal(t, "THEME", resp.Msg.Config.Name)
		assert.EqualValues(t, 2, resp.Msg.Config.TotalOrgConfigs)
	})
}

func TestOrgConfigHandler_ListAllOrgConfigs(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.ListAllOrgConfigsRequest{})

	t.Run("return internal error when listing fails", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().ListAllOrgConfigs(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		// act
		resp, err := s.sut.ListAllOrgConfigs(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeInternal, connect.CodeOf(err))
	})

	t.Run("return all org configs keyed by name", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().ListAllOrgConfigs(gomock.Any(), gomock.Any(), gomock.Any()).Return([]ocdb.ListAllOrgConfigsRow{
			{OrgID: "org-1", KeyName: "THEME", Value: "dark"},
			{OrgID: "org-2", KeyName: "LANG", Value: "en"},
		}, nil)
		s.mockQ.EXPECT().CountAllOrgConfigs(gomock.Any(), gomock.Any()).Return(int64(2), nil)
		// act
		resp, err := s.sut.ListAllOrgConfigs(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Len(t, resp.Msg.Configs, 2)
		assert.Equal(t, "org-1", resp.Msg.Configs[0].OrgId)
		assert.Equal(t, "THEME", resp.Msg.Configs[0].KeyId)
		assert.Equal(t, "dark", resp.Msg.Configs[0].Value)
	})
}
