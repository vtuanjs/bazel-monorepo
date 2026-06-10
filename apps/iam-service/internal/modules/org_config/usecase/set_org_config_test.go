package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
	mock_org_config_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"go.uber.org/mock/gomock"
)

func TestCommand_SetOrgConfig(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", []string{}, "")

	type testSuite struct {
		sut      *command
		mockRepo *mock_org_config_domain.MockOrgConfigRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_org_config_domain.NewMockOrgConfigRepository(ctrl)
		return &testSuite{
			sut:      &command{repo: mockRepo},
			mockRepo: mockRepo,
		}
	}

	t.Run("return error when config key not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.SetOrgConfigInput{OrgID: "org-1", Key: "unknown-key", Value: "val"}
		s.mockRepo.EXPECT().GetConfigKeyByName(ctx, "unknown-key").Return(nil, errors.New("not found"))
		// act
		out, err := s.sut.SetOrgConfig(ctx, in)
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return error when save fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.SetOrgConfigInput{OrgID: "org-1", Key: "feature-x", Value: "true"}
		key := &domain.ConfigKey{ID: "key-1", Name: "feature-x", ValueType: "bool"}
		s.mockRepo.EXPECT().GetConfigKeyByName(ctx, "feature-x").Return(key, nil)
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
		in := domain.SetOrgConfigInput{OrgID: "org-1", Key: "feature-x", Value: "true"}
		key := &domain.ConfigKey{ID: "key-1", Name: "feature-x", ValueType: "bool"}
		saved := &domain.OrgConfig{ID: "cfg-1", OrgID: "org-1", KeyID: "key-1", KeyName: "feature-x", Value: "true"}
		s.mockRepo.EXPECT().GetConfigKeyByName(ctx, "feature-x").Return(key, nil)
		s.mockRepo.EXPECT().SaveOrgConfig(ctx, gomock.Any()).
			Do(func(_ context.Context, cfg domain.OrgConfig) {
				assert.Equal(t, "org-1", cfg.OrgID)
				assert.Equal(t, "key-1", cfg.KeyID)
				assert.Equal(t, "feature-x", cfg.KeyName)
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
