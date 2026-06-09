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

func TestQuery_List(t *testing.T) {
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

	t.Run("return error when list fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockUsers.EXPECT().List(ctx, gomock.Any()).Return(nil, int64(0), errors.New("db error"))
		// act
		_, _, err := s.sut.List(ctx, domain.ListInput{Limit: 10})
		// assert
		assert.Error(t, err)
	})

	t.Run("return users with default limit 50 when limit is zero", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockUsers.EXPECT().List(ctx, domain.ListParams{Limit: 50}).Return([]*domain.User{}, int64(0), nil)
		// act
		_, _, err := s.sut.List(ctx, domain.ListInput{Limit: 0})
		// assert
		assert.Nil(t, err)
	})

	t.Run("return users with default limit 50 when limit exceeds 100", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockUsers.EXPECT().List(ctx, domain.ListParams{Limit: 50}).Return([]*domain.User{}, int64(0), nil)
		// act
		_, _, err := s.sut.List(ctx, domain.ListInput{Limit: 200})
		// assert
		assert.Nil(t, err)
	})

	t.Run("return users and total when list succeeds", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		users := []*domain.User{{ID: "u1"}, {ID: "u2"}}
		s.mockUsers.EXPECT().List(ctx, domain.ListParams{Limit: 20, Skip: 5}).Return(users, int64(2), nil)
		// act
		out, total, err := s.sut.List(ctx, domain.ListInput{Limit: 20, Skip: 5})
		// assert
		assert.Nil(t, err)
		assert.Equal(t, int64(2), total)
		assert.Len(t, out, 2)
	})
}
