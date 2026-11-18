package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	mock_user_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestCommand_ActivateUser(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut       *Command
		mockUsers *mock_user_domain.MockUserRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mu := mock_user_domain.NewMockUserRepository(ctrl)
		return &testSuite{sut: &Command{users: mu}, mockUsers: mu}
	}

	t.Run("return error when user not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockUsers.EXPECT().RetryUpdateUser(gomock.Any(), "u1", gomock.Any()).
			Return(nil, errs.NewNotFoundError("USER_NOT_FOUND", "user not found", nil))
		// act
		_, err := s.sut.ActivateUser(ctx, "u1")
		// assert
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return error when update fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockUsers.EXPECT().RetryUpdateUser(gomock.Any(), "u1", gomock.Any()).Return(nil, errors.New("db error"))
		// act
		_, err := s.sut.ActivateUser(ctx, "u1")
		// assert
		assert.Error(t, err)
	})

	t.Run("return user output with activated set to true", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		stored := &domain.User{ID: "u1", Activated: false}
		s.mockUsers.EXPECT().RetryUpdateUser(gomock.Any(), "u1", gomock.Any()).
			DoAndReturn(mutateReturn(stored))
		authCtx := cserver.SetAuthClaims(ctx, "admin-1", "jti", "")
		// act
		out, err := s.sut.ActivateUser(authCtx, "u1")
		// assert
		assert.Nil(t, err)
		assert.True(t, out.Activated)
		assert.Equal(t, "admin-1", stored.UpdatedByID)
		assert.NotNil(t, out.UpdatedAt)
	})
}

func TestCommand_BlockUser(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut       *Command
		mockUsers *mock_user_domain.MockUserRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mu := mock_user_domain.NewMockUserRepository(ctrl)
		return &testSuite{sut: &Command{users: mu}, mockUsers: mu}
	}

	t.Run("return error when user not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockUsers.EXPECT().RetryUpdateUser(gomock.Any(), "u1", gomock.Any()).
			Return(nil, errs.NewNotFoundError("USER_NOT_FOUND", "user not found", nil))
		// act
		_, err := s.sut.BlockUser(ctx, "u1")
		// assert
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return error when update fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockUsers.EXPECT().RetryUpdateUser(gomock.Any(), "u1", gomock.Any()).Return(nil, errors.New("db error"))
		// act
		_, err := s.sut.BlockUser(ctx, "u1")
		// assert
		assert.Error(t, err)
	})

	t.Run("return user output with locked set to true", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockUsers.EXPECT().RetryUpdateUser(gomock.Any(), "u1", gomock.Any()).
			DoAndReturn(mutateReturn(&domain.User{ID: "u1", Locked: false}))
		// act
		out, err := s.sut.BlockUser(ctx, "u1")
		// assert
		assert.Nil(t, err)
		assert.True(t, out.Locked)
	})
}

func TestCommand_UnlockUser(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut       *Command
		mockUsers *mock_user_domain.MockUserRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mu := mock_user_domain.NewMockUserRepository(ctrl)
		return &testSuite{sut: &Command{users: mu}, mockUsers: mu}
	}

	t.Run("return error when user not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockUsers.EXPECT().RetryUpdateUser(gomock.Any(), "u1", gomock.Any()).
			Return(nil, errs.NewNotFoundError("USER_NOT_FOUND", "user not found", nil))
		// act
		_, err := s.sut.UnlockUser(ctx, "u1")
		// assert
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return error when update fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockUsers.EXPECT().RetryUpdateUser(gomock.Any(), "u1", gomock.Any()).Return(nil, errors.New("db error"))
		// act
		_, err := s.sut.UnlockUser(ctx, "u1")
		// assert
		assert.Error(t, err)
	})

	t.Run("return user output with locked set to false", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockUsers.EXPECT().RetryUpdateUser(gomock.Any(), "u1", gomock.Any()).
			DoAndReturn(mutateReturn(&domain.User{ID: "u1", Locked: true}))
		// act
		out, err := s.sut.UnlockUser(ctx, "u1")
		// assert
		assert.Nil(t, err)
		assert.False(t, out.Locked)
	})
}

func TestCommand_Delete(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut       *Command
		mockUsers *mock_user_domain.MockUserRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mu := mock_user_domain.NewMockUserRepository(ctrl)
		return &testSuite{sut: &Command{users: mu}, mockUsers: mu}
	}

	t.Run("return error when user not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockUsers.EXPECT().RetryUpdateUser(ctx, "u1", gomock.Any()).
			Return(nil, errs.NewNotFoundError("USER_NOT_FOUND", "user not found", nil))
		// act
		err := s.sut.Delete(ctx, "u1")
		// assert
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return error when update fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockUsers.EXPECT().RetryUpdateUser(ctx, "u1", gomock.Any()).Return(nil, errors.New("db error"))
		// act
		err := s.sut.Delete(ctx, "u1")
		// assert
		assert.Error(t, err)
	})

	t.Run("return nil when user deleted", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockUsers.EXPECT().RetryUpdateUser(ctx, "u1", gomock.Any()).
			DoAndReturn(func(_ context.Context, _ string, mutate func(*domain.User) error) (*domain.User, error) {
				u := &domain.User{ID: "u1"}
				if err := mutate(u); err != nil {
					return nil, err
				}
				assert.NotNil(t, u.DeletedAt)
				return u, nil
			})
		// act
		err := s.sut.Delete(ctx, "u1")
		// assert
		assert.Nil(t, err)
	})
}
