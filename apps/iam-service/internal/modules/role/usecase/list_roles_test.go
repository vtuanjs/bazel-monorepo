package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	roledomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain"
	mock_role_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain/mock"
	"go.uber.org/mock/gomock"
)

func TestQuery_List(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut       *query
		mockRoles *mock_role_domain.MockRoleRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRoles := mock_role_domain.NewMockRoleRepository(ctrl)
		return &testSuite{
			sut:       &query{roles: mockRoles},
			mockRoles: mockRoles,
		}
	}

	t.Run("return error when list fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockRoles.EXPECT().List(ctx).Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.List(ctx)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return empty list when no roles exist", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockRoles.EXPECT().List(ctx).Return([]*roledomain.Role{}, nil)
		// act
		out, err := s.sut.List(ctx)
		// assert
		assert.Nil(t, err)
		assert.Empty(t, out)
	})

	t.Run("return role outputs when list succeeds", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		roles := []*roledomain.Role{
			{ID: "r1", Name: "Admin", Group: "INTERNAL"},
			{ID: "r2", Name: "Member", Group: "INTERNAL"},
		}
		s.mockRoles.EXPECT().List(ctx).Return(roles, nil)
		// act
		out, err := s.sut.List(ctx)
		// assert
		assert.Nil(t, err)
		assert.Len(t, out, 2)
		assert.Equal(t, "r1", out[0].ID)
		assert.Equal(t, "r2", out[1].ID)
	})
}
