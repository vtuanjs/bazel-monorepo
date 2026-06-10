package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	userdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/repository/db"
	mockdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/repository/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"go.uber.org/mock/gomock"
)

func TestQuery_GetCurrentUser(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	authCtx := cserver.SetAuthClaims(ctx, "u1", "jti", []string{}, "")

	type testSuite struct {
		sut   *query
		mockQ *mockdb.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mq := mockdb.NewMockQuerier(ctrl)
		return &testSuite{sut: &query{q: mq}, mockQ: mq}
	}

	t.Run("return not found error when row is nil", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetUserByID(authCtx, gomock.Any(), userdb.GetUserByIDParams{ID: "u1"}).Return(nil, nil)
		// act
		_, err := s.sut.GetCurrentUser(authCtx)
		// assert
		assert.Error(t, err)
	})

	t.Run("return user output when found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		row := &userdb.GetUserByIDRow{ID: "u1", Email: "user@test.com"}
		s.mockQ.EXPECT().GetUserByID(authCtx, gomock.Any(), userdb.GetUserByIDParams{ID: "u1"}).Return(row, nil)
		// act
		out, err := s.sut.GetCurrentUser(authCtx)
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
		sut   *query
		mockQ *mockdb.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mq := mockdb.NewMockQuerier(ctrl)
		return &testSuite{sut: &query{q: mq}, mockQ: mq}
	}

	t.Run("return not found error when row is nil", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetUserByID(ctx, gomock.Any(), userdb.GetUserByIDParams{ID: "u1"}).Return(nil, nil)
		// act
		_, err := s.sut.GetByID(ctx, "u1")
		// assert
		assert.Error(t, err)
	})

	t.Run("return user output when found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		row := &userdb.GetUserByIDRow{ID: "u1", Email: "user@test.com", Name: "Test"}
		s.mockQ.EXPECT().GetUserByID(ctx, gomock.Any(), userdb.GetUserByIDParams{ID: "u1"}).Return(row, nil)
		// act
		out, err := s.sut.GetByID(ctx, "u1")
		// assert
		assert.Nil(t, err)
		assert.Equal(t, "u1", out.ID)
	})
}
