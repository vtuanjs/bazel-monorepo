package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
	mock_org_config_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain/mock"
	ocdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/repository/db"
	mock_org_config_repo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/repository/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestCommand_SetOrgConfig(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", "")

	type testSuite struct {
		sut      *Command
		mockRepo *mock_org_config_domain.MockOrgConfigRepository
		mockDB   *mock_org_config_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_org_config_domain.NewMockOrgConfigRepository(ctrl)
		mockDB := mock_org_config_repo.NewMockQuerier(ctrl)
		return &testSuite{
			sut:      &Command{q: mockDB, repo: mockRepo},
			mockRepo: mockRepo,
			mockDB:   mockDB,
		}
	}

	t.Run("return not found error when config key does not exist", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.SetOrgConfigInput{OrgID: "org-1", KeyID: "nonexistent-key", Value: "true"}
		s.mockDB.EXPECT().GetConfigKeyByName(ctx, gomock.Any(), ocdb.GetConfigKeyByNameParams{Name: "nonexistent-key"}).
			Return(nil, nil)
		// act
		out, err := s.sut.SetOrgConfig(ctx, in)
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return error when save fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.SetOrgConfigInput{OrgID: "org-1", KeyID: "key-name", Value: "true"}
		s.mockDB.EXPECT().GetConfigKeyByName(ctx, gomock.Any(), ocdb.GetConfigKeyByNameParams{Name: "key-name"}).
			Return(&ocdb.GetConfigKeyByNameRow{ID: "key-uuid-1", Name: "key-name"}, nil)
		s.mockRepo.EXPECT().SaveOrgConfig(ctx, gomock.Any()).Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.SetOrgConfig(ctx, in)
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return org config when saved successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.SetOrgConfigInput{OrgID: "org-1", KeyID: "key-name", Value: "true"}
		s.mockDB.EXPECT().GetConfigKeyByName(ctx, gomock.Any(), ocdb.GetConfigKeyByNameParams{Name: "key-name"}).
			Return(&ocdb.GetConfigKeyByNameRow{ID: "key-uuid-1", Name: "key-name"}, nil)
		saved := &domain.OrgConfig{ID: "cfg-1", OrgID: "org-1", KeyID: "key-uuid-1", KeyName: "key-name", Value: "true"}
		s.mockRepo.EXPECT().SaveOrgConfig(ctx, gomock.Any()).
			Do(func(_ context.Context, cfg domain.OrgConfig) {
				assert.Equal(t, "org-1", cfg.OrgID)
				assert.Equal(t, "key-uuid-1", cfg.KeyID)
				assert.Equal(t, "key-name", cfg.KeyName)
				assert.Equal(t, "true", cfg.Value)
				assert.Equal(t, "actor-1", *cfg.CreatedByID)
				assert.Equal(t, "actor-1", *cfg.UpdatedByID)
			}).
			Return(saved, nil)
		// act
		out, err := s.sut.SetOrgConfig(ctx, in)
		// assert
		assert.Nil(t, err)
		assert.Equal(t, saved, out)
	})
}

func TestCommand_DeleteOrgConfig(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", "")

	type testSuite struct {
		sut      *Command
		mockRepo *mock_org_config_domain.MockOrgConfigRepository
		mockDB   *mock_org_config_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_org_config_domain.NewMockOrgConfigRepository(ctrl)
		mockDB := mock_org_config_repo.NewMockQuerier(ctrl)
		return &testSuite{
			sut:      &Command{q: mockDB, repo: mockRepo},
			mockRepo: mockRepo,
			mockDB:   mockDB,
		}
	}

	t.Run("return not found error when config not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockDB.EXPECT().GetOrgConfigByKeyName(ctx, gomock.Any(), ocdb.GetOrgConfigByKeyNameParams{OrgID: "org-1", Name: "key-missing"}).
			Return(nil, nil)
		// act
		out, err := s.sut.DeleteOrgConfig(ctx, "org-1", "key-missing")
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return error when update fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockDB.EXPECT().GetOrgConfigByKeyName(ctx, gomock.Any(), ocdb.GetOrgConfigByKeyNameParams{OrgID: "org-1", Name: "key-name"}).
			Return(&ocdb.GetOrgConfigByKeyNameRow{ID: "cfg-1", OrgID: "org-1", KeyID: "key-uuid-1", KeyName: "key-name"}, nil)
		s.mockRepo.EXPECT().RetryUpdateOrgConfig(ctx, "cfg-1", gomock.Any()).Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.DeleteOrgConfig(ctx, "org-1", "key-name")
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return deleted config when successful", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockDB.EXPECT().GetOrgConfigByKeyName(ctx, gomock.Any(), ocdb.GetOrgConfigByKeyNameParams{OrgID: "org-1", Name: "key-name"}).
			Return(&ocdb.GetOrgConfigByKeyNameRow{ID: "cfg-1", OrgID: "org-1", KeyID: "key-uuid-1", KeyName: "key-name"}, nil)
		s.mockRepo.EXPECT().RetryUpdateOrgConfig(ctx, "cfg-1", gomock.Any()).
			DoAndReturn(func(_ context.Context, _ string, mutateFn func(*domain.OrgConfig) error) (*domain.OrgConfig, error) {
				cfg := &domain.OrgConfig{ID: "cfg-1", OrgID: "org-1", KeyID: "key-uuid-1"}
				err := mutateFn(cfg)
				assert.NoError(t, err)
				assert.NotNil(t, cfg.DeletedAt)
				assert.Equal(t, "actor-1", *cfg.UpdatedByID)
				assert.NotNil(t, cfg.UpdatedAt)
				assert.Equal(t, "key-name", cfg.KeyName)
				return cfg, nil
			})
		// act
		out, err := s.sut.DeleteOrgConfig(ctx, "org-1", "key-name")
		// assert
		assert.Nil(t, err)
		assert.Equal(t, "cfg-1", out.ID)
		assert.NotNil(t, out.DeletedAt)
		assert.Equal(t, "key-name", out.KeyName)
	})
}
