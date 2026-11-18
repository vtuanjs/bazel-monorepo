package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/domain"
	mock_feature_flag_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/domain/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

// mutateReturn invokes the captured mutateFn against ff and returns it,
// mirroring RetryUpdateFeatureFlag's success path.
func mutateReturn(ff *domain.FeatureFlag) func(context.Context, string, func(*domain.FeatureFlag) error) (*domain.FeatureFlag, error) {
	return func(_ context.Context, _ string, mutate func(*domain.FeatureFlag) error) (*domain.FeatureFlag, error) {
		if err := mutate(ff); err != nil {
			return nil, err
		}
		return ff, nil
	}
}

func TestCommand_UpdateFeatureFlag(t *testing.T) {
	t.Parallel()
	// Carry a stub tx so the command's transaction.WithTx runs its callback
	// inline (the command's db pool is nil in unit tests).
	ctx := cserver.SetAuthClaims(testutil.StubTxCtx(context.Background()), "actor-1", "jti", "")

	type testSuite struct {
		sut      *Command
		mockRepo *mock_feature_flag_domain.MockFeatureFlagRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_feature_flag_domain.NewMockFeatureFlagRepository(ctrl)
		return &testSuite{
			sut:      &Command{repo: mockRepo},
			mockRepo: mockRepo,
		}
	}

	t.Run("return error when RetryUpdateFeatureFlag fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		repoErr := errors.New("db error")
		s.mockRepo.EXPECT().RetryUpdateFeatureFlag(gomock.Any(), "f1", gomock.Any()).Return(nil, repoErr)
		// act
		_, err := s.sut.UpdateFeatureFlag(ctx, domain.UpdateFeatureFlagInput{ID: "f1", Enabled: true})
		// assert
		assert.ErrorIs(t, err, repoErr)
	})

	t.Run("return error when ListOrgIDs fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		repoErr := errors.New("db error")
		flag := &domain.FeatureFlag{ID: "f1", Name: "my-flag"}
		s.mockRepo.EXPECT().RetryUpdateFeatureFlag(gomock.Any(), "f1", gomock.Any()).DoAndReturn(mutateReturn(flag))
		s.mockRepo.EXPECT().ListOrgIDs(gomock.Any(), "f1").Return(nil, repoErr)
		// act
		_, err := s.sut.UpdateFeatureFlag(ctx, domain.UpdateFeatureFlagInput{ID: "f1", Enabled: true})
		// assert
		assert.ErrorIs(t, err, repoErr)
	})

	t.Run("return error when AddOrgs fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		repoErr := errors.New("db error")
		flag := &domain.FeatureFlag{ID: "f1", Name: "my-flag"}
		s.mockRepo.EXPECT().RetryUpdateFeatureFlag(gomock.Any(), "f1", gomock.Any()).DoAndReturn(mutateReturn(flag))
		s.mockRepo.EXPECT().ListOrgIDs(gomock.Any(), "f1").Return([]string{}, nil)
		s.mockRepo.EXPECT().AddOrgs(gomock.Any(), "f1", []string{"org1"}, "actor-1").Return(repoErr)
		// act
		_, err := s.sut.UpdateFeatureFlag(ctx, domain.UpdateFeatureFlagInput{ID: "f1", OrgIDs: []string{"org1"}})
		// assert
		assert.ErrorIs(t, err, repoErr)
	})

	t.Run("return error when RemoveOrgs fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		repoErr := errors.New("db error")
		flag := &domain.FeatureFlag{ID: "f1", Name: "my-flag"}
		s.mockRepo.EXPECT().RetryUpdateFeatureFlag(gomock.Any(), "f1", gomock.Any()).DoAndReturn(mutateReturn(flag))
		s.mockRepo.EXPECT().ListOrgIDs(gomock.Any(), "f1").Return([]string{"org1"}, nil)
		s.mockRepo.EXPECT().RemoveOrgs(gomock.Any(), "f1", []string{"org1"}).Return(repoErr)
		// act
		_, err := s.sut.UpdateFeatureFlag(ctx, domain.UpdateFeatureFlagInput{ID: "f1", OrgIDs: []string{}})
		// assert
		assert.ErrorIs(t, err, repoErr)
	})

	t.Run("return updated flag and sync orgs when update succeeds", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		flag := &domain.FeatureFlag{ID: "f1", Name: "my-flag"}
		in := domain.UpdateFeatureFlagInput{
			ID:          "f1",
			Description: "desc",
			Enabled:     true,
			Inverse:     true,
			OrgIDs:      []string{"org2", "org3"},
		}
		s.mockRepo.EXPECT().RetryUpdateFeatureFlag(gomock.Any(), "f1", gomock.Any()).DoAndReturn(
			func(_ context.Context, _ string, mutate func(*domain.FeatureFlag) error) (*domain.FeatureFlag, error) {
				assert.NoError(t, mutate(flag))
				assert.Equal(t, "actor-1", *flag.UpdatedByID)
				assert.NotNil(t, flag.UpdatedAt)
				assert.True(t, flag.Enabled)
				assert.True(t, flag.Inverse)
				assert.Equal(t, "desc", *flag.Description)
				return flag, nil
			},
		)
		// current = {org1, org2}; desired = {org2, org3} → add org3, remove org1
		s.mockRepo.EXPECT().ListOrgIDs(gomock.Any(), "f1").Return([]string{"org1", "org2"}, nil)
		s.mockRepo.EXPECT().AddOrgs(gomock.Any(), "f1", []string{"org3"}, "actor-1").Return(nil)
		s.mockRepo.EXPECT().RemoveOrgs(gomock.Any(), "f1", []string{"org1"}).Return(nil)
		// act
		out, err := s.sut.UpdateFeatureFlag(ctx, in)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, flag, out)
	})
}

func TestCommand_AddFeatureFlagOrgs(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", "")

	type testSuite struct {
		sut      *Command
		mockRepo *mock_feature_flag_domain.MockFeatureFlagRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_feature_flag_domain.NewMockFeatureFlagRepository(ctrl)
		return &testSuite{
			sut:      &Command{repo: mockRepo},
			mockRepo: mockRepo,
		}
	}

	t.Run("return error when AddOrgs fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		repoErr := errors.New("db error")
		s.mockRepo.EXPECT().AddOrgs(ctx, "f1", []string{"org1"}, "actor-1").Return(repoErr)
		// act
		_, err := s.sut.AddFeatureFlagOrgs(ctx, "f1", []string{"org1"})
		// assert
		assert.ErrorIs(t, err, repoErr)
	})

	t.Run("return error when GetFeatureFlagByID fails after AddOrgs", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		repoErr := errors.New("db error")
		s.mockRepo.EXPECT().AddOrgs(ctx, "f1", []string{"org1"}, "actor-1").Return(nil)
		s.mockRepo.EXPECT().GetFeatureFlagByID(ctx, "f1").Return(nil, repoErr)
		// act
		_, err := s.sut.AddFeatureFlagOrgs(ctx, "f1", []string{"org1"})
		// assert
		assert.ErrorIs(t, err, repoErr)
	})

	t.Run("return feature flag when orgs added successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		flag := &domain.FeatureFlag{ID: "f1", Name: "my-flag"}
		s.mockRepo.EXPECT().AddOrgs(ctx, "f1", []string{"org1"}, "actor-1").Return(nil)
		s.mockRepo.EXPECT().GetFeatureFlagByID(ctx, "f1").Return(flag, nil)
		// act
		out, err := s.sut.AddFeatureFlagOrgs(ctx, "f1", []string{"org1"})
		// assert
		assert.Nil(t, err)
		assert.Equal(t, flag, out)
	})
}

func TestCommand_RemoveFeatureFlagOrgs(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut      *Command
		mockRepo *mock_feature_flag_domain.MockFeatureFlagRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_feature_flag_domain.NewMockFeatureFlagRepository(ctrl)
		return &testSuite{
			sut:      &Command{repo: mockRepo},
			mockRepo: mockRepo,
		}
	}

	t.Run("return error when RemoveOrgs fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		repoErr := errors.New("db error")
		s.mockRepo.EXPECT().RemoveOrgs(ctx, "f1", []string{"org1"}).Return(repoErr)
		// act
		_, err := s.sut.RemoveFeatureFlagOrgs(ctx, "f1", []string{"org1"})
		// assert
		assert.ErrorIs(t, err, repoErr)
	})

	t.Run("return error when GetFeatureFlagByID fails after RemoveOrgs", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		repoErr := errors.New("db error")
		s.mockRepo.EXPECT().RemoveOrgs(ctx, "f1", []string{"org1"}).Return(nil)
		s.mockRepo.EXPECT().GetFeatureFlagByID(ctx, "f1").Return(nil, repoErr)
		// act
		_, err := s.sut.RemoveFeatureFlagOrgs(ctx, "f1", []string{"org1"})
		// assert
		assert.ErrorIs(t, err, repoErr)
	})

	t.Run("return feature flag when orgs removed successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		flag := &domain.FeatureFlag{ID: "f1", Name: "my-flag"}
		s.mockRepo.EXPECT().RemoveOrgs(ctx, "f1", []string{"org1"}).Return(nil)
		s.mockRepo.EXPECT().GetFeatureFlagByID(ctx, "f1").Return(flag, nil)
		// act
		out, err := s.sut.RemoveFeatureFlagOrgs(ctx, "f1", []string{"org1"})
		// assert
		assert.Nil(t, err)
		assert.Equal(t, flag, out)
	})
}
