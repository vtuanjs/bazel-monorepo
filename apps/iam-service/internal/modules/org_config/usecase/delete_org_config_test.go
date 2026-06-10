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

func TestCommand_DeleteOrgConfig(t *testing.T) {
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

	t.Run("return error when config not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockRepo.EXPECT().GetOrgConfigByKeyNameForCmd(ctx, "org-1", "missing-key").Return(nil, errors.New("not found"))
		// act
		out, err := s.sut.DeleteOrgConfig(ctx, "org-1", "missing-key")
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return error when save fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		existing := &domain.OrgConfig{ID: "cfg-1", OrgID: "org-1", KeyName: "feature-x"}
		s.mockRepo.EXPECT().GetOrgConfigByKeyNameForCmd(ctx, "org-1", "feature-x").Return(existing, nil)
		s.mockRepo.EXPECT().SaveOrgConfig(ctx, gomock.Any()).Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.DeleteOrgConfig(ctx, "org-1", "feature-x")
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return deleted config when successful", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		existing := &domain.OrgConfig{ID: "cfg-1", OrgID: "org-1", KeyName: "feature-x"}
		deleted := &domain.OrgConfig{ID: "cfg-1", OrgID: "org-1", KeyName: "feature-x"}
		s.mockRepo.EXPECT().GetOrgConfigByKeyNameForCmd(ctx, "org-1", "feature-x").Return(existing, nil)
		s.mockRepo.EXPECT().SaveOrgConfig(ctx, gomock.Any()).
			Do(func(_ context.Context, cfg domain.OrgConfig) {
				assert.NotNil(t, cfg.DeletedAt)
				assert.Equal(t, "actor-1", *cfg.UpdatedByID)
			}).
			Return(deleted, nil)
		// act
		out, err := s.sut.DeleteOrgConfig(ctx, "org-1", "feature-x")
		// assert
		assert.Nil(t, err)
		assert.Equal(t, deleted, out)
	})
}
