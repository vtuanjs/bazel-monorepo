package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	roledb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/repository/db"
	mockdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/repository/mock"
)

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

	t.Run("return error when query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetRoleByID(ctx, gomock.Any(), roledb.GetRoleByIDParams{ID: "r1"}).Return(nil, errors.New("db error"))
		out, err := s.sut.GetByID(ctx, "r1")
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return not found error when row is nil", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetRoleByID(ctx, gomock.Any(), roledb.GetRoleByIDParams{ID: "r1"}).Return(nil, nil)
		out, err := s.sut.GetByID(ctx, "r1")
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return role output when found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		row := &roledb.GetRoleByIDRow{ID: "r1", Name: "Admin"}
		s.mockQ.EXPECT().GetRoleByID(ctx, gomock.Any(), roledb.GetRoleByIDParams{ID: "r1"}).Return(row, nil)
		out, err := s.sut.GetByID(ctx, "r1")
		assert.Nil(t, err)
		assert.Equal(t, "r1", out.ID)
		assert.Equal(t, "Admin", out.Name)
	})
}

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
		s.mockQ.EXPECT().ListRoles(ctx, gomock.Any()).Return(nil, errors.New("db error"))
		out, err := s.sut.List(ctx)
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return empty list when no roles exist", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().ListRoles(ctx, gomock.Any()).Return([]roledb.ListRolesRow{}, nil)
		out, err := s.sut.List(ctx)
		assert.Nil(t, err)
		assert.Empty(t, out)
	})

	t.Run("return role outputs when list succeeds", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		rows := []roledb.ListRolesRow{
			{ID: "r1", Name: "Admin"},
			{ID: "r2", Name: "Member"},
		}
		s.mockQ.EXPECT().ListRoles(ctx, gomock.Any()).Return(rows, nil)
		out, err := s.sut.List(ctx)
		assert.Nil(t, err)
		assert.Len(t, out, 2)
		assert.Equal(t, "r1", out[0].ID)
		assert.Equal(t, "r2", out[1].ID)
	})
}
