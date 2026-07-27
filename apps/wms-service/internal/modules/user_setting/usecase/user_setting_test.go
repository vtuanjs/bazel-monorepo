package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/user_setting/domain"
	usersettingdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/user_setting/repository/db"
	mock_user_setting_repo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/user_setting/repository/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestCommand_SetUserSetting(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", "")

	type testSuite struct {
		sut   *command
		mockQ *mock_user_setting_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockQ := mock_user_setting_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &command{q: mockQ}, mockQ: mockQ}
	}

	validInput := domain.SetUserSettingInput{
		OrgID: "org-1", UserID: "user-1", Key: "tableColumns", Data: []byte(`["a","b"]`),
	}

	t.Run("reject an empty key", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// act
		out, err := s.sut.SetUserSetting(ctx, domain.SetUserSettingInput{
			OrgID: "org-1", UserID: "user-1", Data: []byte(`1`),
		})
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsValidationError(err))
	})

	t.Run("reject data that is not valid JSON", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// act — would otherwise blow up inside Postgres on the `||` concat
		out, err := s.sut.SetUserSetting(ctx, domain.SetUserSettingInput{
			OrgID: "org-1", UserID: "user-1", Key: "k", Data: []byte(`{not json`),
		})
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsValidationError(err))
	})

	t.Run("return error when the upsert fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().SetUserSettingKey(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, errors.New("db down"))
		// act
		out, err := s.sut.SetUserSetting(ctx, validInput)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("stamp the actor and generate an id for the upsert", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().SetUserSettingKey(gomock.Any(), gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ context.Context, _ any, arg usersettingdb.SetUserSettingKeyParams) (*usersettingdb.UserSetting, error) {
				assert.NotEmpty(t, arg.ID)
				assert.Equal(t, "actor-1", *arg.ActorID)
				assert.Equal(t, "tableColumns", arg.Key)
				return &usersettingdb.UserSetting{
					ID: arg.ID, OrgID: arg.OrgID, UserID: arg.UserID,
					Setting: []byte(`{"tableColumns":["a","b"]}`), Version: 2,
				}, nil
			})
		// act
		out, err := s.sut.SetUserSetting(ctx, validInput)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, int32(2), out.Version)
		assert.JSONEq(t, `{"tableColumns":["a","b"]}`, string(out.Setting))
	})
}

func TestQuery_GetUserSetting(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	t.Run("return error when the query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		mockQ := mock_user_setting_repo.NewMockQuerier(ctrl)
		sut := &query{q: mockQ}
		// arrange
		mockQ.EXPECT().GetUserSetting(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, errors.New("db down"))
		// act
		out, err := sut.GetUserSetting(ctx, "org-1", "user-1")
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return nil without error when nothing has been saved", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		mockQ := mock_user_setting_repo.NewMockQuerier(ctrl)
		sut := &query{q: mockQ}
		// arrange
		mockQ.EXPECT().GetUserSetting(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, nil)
		// act
		out, err := sut.GetUserSetting(ctx, "org-1", "user-1")
		// assert
		assert.NoError(t, err)
		assert.Nil(t, out)
	})

	t.Run("scope the lookup to the org and user", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		mockQ := mock_user_setting_repo.NewMockQuerier(ctrl)
		sut := &query{q: mockQ}
		// arrange
		mockQ.EXPECT().GetUserSetting(gomock.Any(), gomock.Any(),
			usersettingdb.GetUserSettingParams{OrgID: "org-1", UserID: "user-1"}).
			Return(&usersettingdb.UserSetting{
				ID: "us-1", OrgID: "org-1", UserID: "user-1", Setting: []byte(`{"k":1}`),
			}, nil)
		// act
		out, err := sut.GetUserSetting(ctx, "org-1", "user-1")
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "us-1", out.ID)
	})
}
