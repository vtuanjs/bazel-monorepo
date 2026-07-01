package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	userdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/repository/db"
	mockdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/repository/mock"
	"go.uber.org/mock/gomock"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
)

func TestQuery_List(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *query
		mockQ *mockdb.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mq := mockdb.NewMockQuerier(ctrl)
		return &testSuite{sut: &query{q: mq}, mockQ: mq}
	}

	t.Run("return error when list fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().ListUsers(ctx, gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		_, _, err := s.sut.List(ctx, domain.ListInput{Limit: 10})
		assert.Error(t, err)
	})

	t.Run("apply default limit 50 when limit is zero", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().ListUsers(ctx, gomock.Any(), userdb.ListUsersParams{Lmt: 50}).Return([]userdb.ListUsersRow{}, nil)
		s.mockQ.EXPECT().CountUsers(ctx, gomock.Any(), userdb.CountUsersParams{}).Return(int64(0), nil)
		_, _, err := s.sut.List(ctx, domain.ListInput{Limit: 0})
		assert.Nil(t, err)
	})

	t.Run("apply default limit 50 when limit exceeds 100", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().ListUsers(ctx, gomock.Any(), userdb.ListUsersParams{Lmt: 50}).Return([]userdb.ListUsersRow{}, nil)
		s.mockQ.EXPECT().CountUsers(ctx, gomock.Any(), userdb.CountUsersParams{}).Return(int64(0), nil)
		_, _, err := s.sut.List(ctx, domain.ListInput{Limit: 200})
		assert.Nil(t, err)
	})

	t.Run("return users and total when list succeeds", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		rows := []userdb.ListUsersRow{{ID: "u1"}, {ID: "u2"}}
		s.mockQ.EXPECT().ListUsers(ctx, gomock.Any(), userdb.ListUsersParams{Off: 5, Lmt: 20}).Return(rows, nil)
		s.mockQ.EXPECT().CountUsers(ctx, gomock.Any(), userdb.CountUsersParams{}).Return(int64(2), nil)
		out, total, err := s.sut.List(ctx, domain.ListInput{Limit: 20, Offset: 5})
		assert.Nil(t, err)
		assert.Equal(t, int64(2), total)
		assert.Len(t, out, 2)
	})

	t.Run("wrap search term with wildcards when search is set", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		search := "jane"
		wrapped := "%jane%"
		s.mockQ.EXPECT().ListUsers(ctx, gomock.Any(), userdb.ListUsersParams{Search: &wrapped, Lmt: 50}).Return([]userdb.ListUsersRow{}, nil)
		s.mockQ.EXPECT().CountUsers(ctx, gomock.Any(), userdb.CountUsersParams{Search: &wrapped}).Return(int64(0), nil)
		_, _, err := s.sut.List(ctx, domain.ListInput{Search: &search})
		assert.Nil(t, err)
	})
}
