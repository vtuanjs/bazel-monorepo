package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/system_setting/domain"
	systemsettingdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/system_setting/repository/db"
	mock_system_setting_repo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/system_setting/repository/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestQuery_GetSystemSetting(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *Query
		mockQ *mock_system_setting_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockQ := mock_system_setting_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &Query{q: mockQ}, mockQ: mockQ}
	}

	t.Run("return validation error when the setting type is unknown", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// act — no querier expectation: the guard must short-circuit
		out, err := s.sut.GetSystemSetting(ctx, "org-1", domain.Type("GHTK_ACCESS_TOKEN"))
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsValidationError(err))
	})

	t.Run("return error when the query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().GetSystemSettingByType(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, errors.New("db down"))
		// act
		out, err := s.sut.GetSystemSetting(ctx, "org-1", domain.TypeNinjavanAccessToken)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return nil without error when no token is stored yet", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().GetSystemSettingByType(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, nil)
		// act
		out, err := s.sut.GetSystemSetting(ctx, "org-1", domain.TypeAhamoveAccessToken)
		// assert
		assert.NoError(t, err)
		assert.Nil(t, out)
	})

	t.Run("return the token scoped to the org and carrier", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().GetSystemSettingByType(gomock.Any(), gomock.Any(),
			systemsettingdb.GetSystemSettingByTypeParams{
				OrgID:       "org-1",
				SettingType: systemsettingdb.SystemSettingTypeNINJAVANACCESSTOKEN,
			}).
			Return(&systemsettingdb.SystemSetting{
				ID:          "ss-1",
				OrgID:       "org-1",
				SettingType: systemsettingdb.SystemSettingTypeNINJAVANACCESSTOKEN,
				AccessToken: "njv-token",
				Version:     3,
			}, nil)
		// act
		out, err := s.sut.GetSystemSetting(ctx, "org-1", domain.TypeNinjavanAccessToken)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "njv-token", out.AccessToken)
		assert.Equal(t, "NINJAVAN_ACCESS_TOKEN", out.SettingType)
		assert.EqualValues(t, 3, out.Version)
	})
}
