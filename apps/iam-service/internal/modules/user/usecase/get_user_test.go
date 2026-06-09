package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	mock_user_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain/mock"
	"go.uber.org/mock/gomock"
)

func TestQuery_GetCurrentUser(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut       *query
		mockUsers *mock_user_domain.MockUserRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mu := mock_user_domain.NewMockUserRepository(ctrl)
		return &testSuite{sut: &query{users: mu}, mockUsers: mu}
	}

	t.Run("return error when user not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockUsers.EXPECT().FindByID(ctx, "u1").Return(nil, domain.ErrNotFound)
		// act
		_, err := s.sut.GetCurrentUser(ctx, "u1")
		// assert
		assert.ErrorIs(t, err, domain.ErrNotFound)
	})

	t.Run("return user output when found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		u := &domain.User{ID: "u1", Email: "user@test.com"}
		s.mockUsers.EXPECT().FindByID(ctx, "u1").Return(u, nil)
		// act
		out, err := s.sut.GetCurrentUser(ctx, "u1")
		// assert
		assert.Nil(t, err)
		assert.Equal(t, "u1", out.ID)
		assert.Equal(t, "user@test.com", out.Email)
	})
}

func TestQuery_GetByID(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut       *query
		mockUsers *mock_user_domain.MockUserRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mu := mock_user_domain.NewMockUserRepository(ctrl)
		return &testSuite{sut: &query{users: mu}, mockUsers: mu}
	}

	t.Run("return error when user not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockUsers.EXPECT().FindByID(ctx, "u1").Return(nil, domain.ErrNotFound)
		// act
		_, err := s.sut.GetByID(ctx, "u1")
		// assert
		assert.ErrorIs(t, err, domain.ErrNotFound)
	})

	t.Run("return user output when found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		u := &domain.User{ID: "u1", Email: "user@test.com", Name: "Test"}
		s.mockUsers.EXPECT().FindByID(ctx, "u1").Return(u, nil)
		// act
		out, err := s.sut.GetByID(ctx, "u1")
		// assert
		assert.Nil(t, err)
		assert.Equal(t, "u1", out.ID)
	})
}
