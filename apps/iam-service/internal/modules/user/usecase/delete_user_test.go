package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	mock_user_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"go.uber.org/mock/gomock"
)

func TestCommand_Delete(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut       *command
		mockUsers *mock_user_domain.MockUserRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mu := mock_user_domain.NewMockUserRepository(ctrl)
		return &testSuite{sut: &command{users: mu}, mockUsers: mu}
	}

	t.Run("return error when user not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockUsers.EXPECT().GetUserByIDForCmd(ctx, "u1").Return(nil, errs.NewNotFoundError("USER_NOT_FOUND", "user not found", nil))
		// act
		err := s.sut.Delete(ctx, "u1")
		// assert
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return error when save fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		u := &domain.User{ID: "u1"}
		s.mockUsers.EXPECT().GetUserByIDForCmd(ctx, "u1").Return(u, nil)
		s.mockUsers.EXPECT().SaveUser(ctx, gomock.Any()).Return(nil, errors.New("db error"))
		// act
		err := s.sut.Delete(ctx, "u1")
		// assert
		assert.Error(t, err)
	})

	t.Run("return nil when user deleted", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		u := &domain.User{ID: "u1"}
		s.mockUsers.EXPECT().GetUserByIDForCmd(ctx, "u1").Return(u, nil)
		s.mockUsers.EXPECT().SaveUser(ctx, gomock.Any()).Return(u, nil)
		// act
		err := s.sut.Delete(ctx, "u1")
		// assert
		assert.Nil(t, err)
	})
}
