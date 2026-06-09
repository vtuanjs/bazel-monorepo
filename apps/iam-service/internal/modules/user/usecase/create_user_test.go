package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	mock_user_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain/mock"
	"go.uber.org/mock/gomock"
)

func TestCommand_RegisterUser(t *testing.T) {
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

	t.Run("return error when checking email existence fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.CreateInput{Email: "test@example.com", Password: "pass"}
		s.mockUsers.EXPECT().ExistsByEmail(ctx, in.Email).Return(false, errors.New("db error"))
		// act
		_, err := s.sut.RegisterUser(ctx, in)
		// assert
		assert.Error(t, err)
	})

	t.Run("return error when email already exists", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.CreateInput{Email: "test@example.com", Password: "pass"}
		s.mockUsers.EXPECT().ExistsByEmail(ctx, in.Email).Return(true, nil)
		// act
		_, err := s.sut.RegisterUser(ctx, in)
		// assert
		assert.ErrorIs(t, err, domain.ErrEmailAlreadyExists)
	})

	t.Run("return error when saving user fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.CreateInput{Email: "test@example.com", Password: "pass"}
		s.mockUsers.EXPECT().ExistsByEmail(ctx, in.Email).Return(false, nil)
		s.mockUsers.EXPECT().Save(ctx, gomock.Any()).Return(errors.New("db error"))
		// act
		_, err := s.sut.RegisterUser(ctx, in)
		// assert
		assert.Error(t, err)
	})

	t.Run("return user output when registration succeeds", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.CreateInput{Email: "test@example.com", Password: "pass", Name: "Test User"}
		s.mockUsers.EXPECT().ExistsByEmail(ctx, in.Email).Return(false, nil)
		s.mockUsers.EXPECT().Save(ctx, gomock.Any()).Return(nil)
		s.mockUsers.EXPECT().SaveCode(ctx, gomock.Any()).Return(nil)
		// act
		out, err := s.sut.RegisterUser(ctx, in)
		// assert
		assert.Nil(t, err)
		assert.NotNil(t, out)
		assert.Equal(t, "test@example.com", out.Email)
	})
}
