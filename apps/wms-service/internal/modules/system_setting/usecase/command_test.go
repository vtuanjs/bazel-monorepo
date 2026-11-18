package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/system_setting/domain"
	mock_system_setting_domain "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/system_setting/domain/mock"
	systemsettingdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/system_setting/repository/db"
	mock_system_setting_repo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/system_setting/repository/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestCommand_SaveSystemSetting(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", "")

	type testSuite struct {
		sut      *Command
		mockRepo *mock_system_setting_domain.MockSystemSettingRepository
		mockQ    *mock_system_setting_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_system_setting_domain.NewMockSystemSettingRepository(ctrl)
		mockQ := mock_system_setting_repo.NewMockQuerier(ctrl)
		return &testSuite{
			sut:      &Command{repo: mockRepo, q: mockQ},
			mockRepo: mockRepo,
			mockQ:    mockQ,
		}
	}

	input := domain.SaveSystemSettingInput{
		OrgID:       "org-1",
		SettingType: domain.TypeNinjavanAccessToken,
		AccessToken: "njv-token",
	}

	existingRow := &systemsettingdb.SystemSetting{ID: "ss-1", OrgID: "org-1", Version: 4}

	// runMutation makes the repo mock behave like the real RetryUpdate: it hands
	// the loaded aggregate to the closure and returns the mutated value.
	runMutation := func(s *testSuite, loaded *domain.SystemSetting) {
		s.mockRepo.EXPECT().RetryUpdateSystemSetting(gomock.Any(), "ss-1", "org-1", gomock.Any()).DoAndReturn(
			func(_ context.Context, _, _ string, mutateFn func(*domain.SystemSetting) error) (*domain.SystemSetting, error) {
				if err := mutateFn(loaded); err != nil {
					return nil, err
				}
				return loaded, nil
			})
	}

	t.Run("return validation error when the setting type is unknown", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// act
		out, err := s.sut.SaveSystemSetting(ctx, domain.SaveSystemSettingInput{
			OrgID: "org-1", SettingType: domain.Type("GHTK_ACCESS_TOKEN"), AccessToken: "t",
		})
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsValidationError(err))
	})

	t.Run("return validation error when the access token is empty", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// act
		out, err := s.sut.SaveSystemSetting(ctx, domain.SaveSystemSettingInput{
			OrgID: "org-1", SettingType: domain.TypeAhamoveAccessToken,
		})
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsValidationError(err))
	})

	t.Run("return error when the lookup fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().GetSystemSettingByType(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, errors.New("db down"))
		// act
		out, err := s.sut.SaveSystemSetting(ctx, input)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("insert and stamp the actor when no token is stored yet", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().GetSystemSettingByType(gomock.Any(), gomock.Any(),
			systemsettingdb.GetSystemSettingByTypeParams{
				OrgID:       "org-1",
				SettingType: systemsettingdb.SystemSettingTypeNINJAVANACCESSTOKEN,
			}).Return(nil, nil)
		s.mockRepo.EXPECT().InsertSystemSetting(gomock.Any(), gomock.Any()).DoAndReturn(
			func(_ context.Context, arg *domain.SystemSetting) (*domain.SystemSetting, error) {
				assert.NotEmpty(t, arg.ID)
				assert.Equal(t, "actor-1", *arg.CreatedByID)
				assert.Equal(t, domain.TypeNinjavanAccessToken, arg.SettingType)
				arg.Version = 1
				return arg, nil
			})
		// act
		out, err := s.sut.SaveSystemSetting(ctx, input)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "njv-token", out.AccessToken)
		assert.EqualValues(t, 1, out.Version)
	})

	t.Run("return error when the insert fails for a non-duplicate reason", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().GetSystemSettingByType(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, nil)
		s.mockRepo.EXPECT().InsertSystemSetting(gomock.Any(), gomock.Any()).
			Return(nil, errors.New("db down"))
		// act
		out, err := s.sut.SaveSystemSetting(ctx, input)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("fall back to the update path when the insert loses the create race", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange — first lookup finds nothing, the insert collides, the second
		// lookup finds the row the winner created.
		gomock.InOrder(
			s.mockQ.EXPECT().GetSystemSettingByType(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, nil),
			s.mockQ.EXPECT().GetSystemSettingByType(gomock.Any(), gomock.Any(), gomock.Any()).Return(existingRow, nil),
		)
		s.mockRepo.EXPECT().InsertSystemSetting(gomock.Any(), gomock.Any()).
			Return(nil, errs.NewDuplicateError("SYSTEM_SETTING_ALREADY_EXISTS", "duplicate", nil))
		loaded := &domain.SystemSetting{ID: "ss-1", OrgID: "org-1", AccessToken: "stale", Version: 4}
		runMutation(s, loaded)
		// act
		out, err := s.sut.SaveSystemSetting(ctx, input)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "njv-token", out.AccessToken)
	})

	t.Run("return conflict when the row vanishes after the duplicate insert", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange — both lookups miss, so there is nothing to update either
		s.mockQ.EXPECT().GetSystemSettingByType(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, nil).Times(2)
		s.mockRepo.EXPECT().InsertSystemSetting(gomock.Any(), gomock.Any()).
			Return(nil, errs.NewDuplicateError("SYSTEM_SETTING_ALREADY_EXISTS", "duplicate", nil))
		// act
		out, err := s.sut.SaveSystemSetting(ctx, input)
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsConflictError(err))
	})

	t.Run("return error when the re-read after a duplicate insert fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		gomock.InOrder(
			s.mockQ.EXPECT().GetSystemSettingByType(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, nil),
			s.mockQ.EXPECT().GetSystemSettingByType(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("db down")),
		)
		s.mockRepo.EXPECT().InsertSystemSetting(gomock.Any(), gomock.Any()).
			Return(nil, errs.NewDuplicateError("SYSTEM_SETTING_ALREADY_EXISTS", "duplicate", nil))
		// act
		out, err := s.sut.SaveSystemSetting(ctx, input)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("replace the token and stamp the actor when a row already exists", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().GetSystemSettingByType(gomock.Any(), gomock.Any(), gomock.Any()).Return(existingRow, nil)
		loaded := &domain.SystemSetting{ID: "ss-1", OrgID: "org-1", AccessToken: "stale", Version: 4}
		runMutation(s, loaded)
		// act
		out, err := s.sut.SaveSystemSetting(ctx, input)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "njv-token", out.AccessToken)
		assert.Equal(t, "actor-1", *loaded.UpdatedByID)
		assert.WithinDuration(t, time.Now(), loaded.UpdatedAt, time.Second)
	})

	t.Run("return error when the update fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().GetSystemSettingByType(gomock.Any(), gomock.Any(), gomock.Any()).Return(existingRow, nil)
		s.mockRepo.EXPECT().RetryUpdateSystemSetting(gomock.Any(), "ss-1", "org-1", gomock.Any()).
			Return(nil, errs.NewConflictError("SYSTEM_SETTING_UPDATE_CONFLICT", "conflict", nil))
		// act
		out, err := s.sut.SaveSystemSetting(ctx, input)
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsConflictError(err))
	})
}
