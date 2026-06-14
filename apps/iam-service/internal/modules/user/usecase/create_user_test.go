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
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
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
		mockDB := testutil.NewMockDB()
		return &testSuite{sut: &command{users: mu, db: mockDB}, mockUsers: mu}
	}

	t.Run("return error when save user fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.CreateInput{Email: "test@example.com", Password: "pass"}
		s.mockUsers.EXPECT().InsertUser(gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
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
		s.mockUsers.EXPECT().InsertUser(gomock.Any(), gomock.Any()).Return(nil, errs.NewDuplicateError("EMAIL_ALREADY_EXISTS", "email already registered", nil))
		// act
		_, err := s.sut.RegisterUser(ctx, in)
		// assert
		assert.True(t, errs.IsDuplicateError(err))
	})

	t.Run("return user output when registration succeeds", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.CreateInput{Email: "test@example.com", Password: "pass", Name: "Test User"}
		saved := &domain.User{ID: "u1", Email: "test@example.com", Name: "Test User"}
		s.mockUsers.EXPECT().InsertUser(gomock.Any(), gomock.Any()).Return(saved, nil)
		s.mockUsers.EXPECT().SaveCode(gomock.Any(), gomock.Any()).Return(nil)
		// act
		out, err := s.sut.RegisterUser(ctx, in)
		// assert
		assert.Nil(t, err)
		assert.NotNil(t, out)
		assert.Equal(t, "test@example.com", out.Email)
	})
}
