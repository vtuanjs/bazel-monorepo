package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	roledb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/repository/db"
	mockdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/repository/mock"
	"go.uber.org/mock/gomock"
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
		row := &roledb.GetRoleByIDRow{ID: "r1", Name: "Admin", Group: "INTERNAL"}
		s.mockQ.EXPECT().GetRoleByID(ctx, gomock.Any(), roledb.GetRoleByIDParams{ID: "r1"}).Return(row, nil)
		out, err := s.sut.GetByID(ctx, "r1")
		assert.Nil(t, err)
		assert.Equal(t, "r1", out.ID)
		assert.Equal(t, "Admin", out.Name)
	})
}
