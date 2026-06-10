package transport

import (
	"context"
	"errors"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain"
	mock_role_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain/mock"
	iamv1 "github.com/vtuanjsorg/monorepo/libs/go/buf/iam/v1"
)

func TestRoleHandler_CreateRole(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_role_domain.MockRoleCommandPort
		mockQry *mock_role_domain.MockRoleQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_role_domain.NewMockRoleCommandPort(ctrl)
		qry := mock_role_domain.NewMockRoleQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when command fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockCmd.EXPECT().Create(ctx, domain.CreateInput{Name: "Admin", Group: "INTERNAL", Description: "admin role"}).
			Return(nil, errors.New("duplicate name"))
		// act
		resp, err := s.sut.CreateRole(ctx, connect.NewRequest(&iamv1.CreateRoleRequest{Name: "Admin", Description: "admin role"}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return role on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		out := &domain.RoleOutput{ID: "role-1", Name: "Admin", Group: "INTERNAL"}
		s.mockCmd.EXPECT().Create(ctx, domain.CreateInput{Name: "Admin", Group: "INTERNAL", Description: "admin role"}).
			Return(out, nil)
		// act
		resp, err := s.sut.CreateRole(ctx, connect.NewRequest(&iamv1.CreateRoleRequest{Name: "Admin", Description: "admin role"}))
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "role-1", resp.Msg.Role.Id)
		assert.Equal(t, "Admin", resp.Msg.Role.Name)
	})
}

func TestRoleHandler_ListRoles(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_role_domain.MockRoleCommandPort
		mockQry *mock_role_domain.MockRoleQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_role_domain.NewMockRoleCommandPort(ctrl)
		qry := mock_role_domain.NewMockRoleQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQry.EXPECT().List(ctx).Return(nil, errors.New("db error"))
		// act
		resp, err := s.sut.ListRoles(ctx, connect.NewRequest(&iamv1.ListRolesRequest{}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return roles on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		roles := []domain.RoleOutput{{ID: "role-1", Name: "Admin"}, {ID: "role-2", Name: "Viewer"}}
		s.mockQry.EXPECT().List(ctx).Return(roles, nil)
		// act
		resp, err := s.sut.ListRoles(ctx, connect.NewRequest(&iamv1.ListRolesRequest{}))
		// assert
		assert.NoError(t, err)
		assert.Len(t, resp.Msg.Roles, 2)
		assert.Equal(t, "role-1", resp.Msg.Roles[0].Id)
	})
}

func TestRoleHandler_GetRole(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_role_domain.MockRoleCommandPort
		mockQry *mock_role_domain.MockRoleQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_role_domain.NewMockRoleCommandPort(ctrl)
		qry := mock_role_domain.NewMockRoleQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQry.EXPECT().GetByID(ctx, "role-1").Return(nil, errors.New("not found"))
		// act
		resp, err := s.sut.GetRole(ctx, connect.NewRequest(&iamv1.GetRoleRequest{Id: "role-1"}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return role on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		out := &domain.RoleOutput{ID: "role-1", Name: "Admin"}
		s.mockQry.EXPECT().GetByID(ctx, "role-1").Return(out, nil)
		// act
		resp, err := s.sut.GetRole(ctx, connect.NewRequest(&iamv1.GetRoleRequest{Id: "role-1"}))
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "role-1", resp.Msg.Role.Id)
	})
}

func TestRoleHandler_DeleteRole(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_role_domain.MockRoleCommandPort
		mockQry *mock_role_domain.MockRoleQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_role_domain.NewMockRoleCommandPort(ctrl)
		qry := mock_role_domain.NewMockRoleQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when command fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockCmd.EXPECT().Delete(ctx, "role-1").Return(errors.New("in use"))
		// act
		resp, err := s.sut.DeleteRole(ctx, connect.NewRequest(&iamv1.DeleteRoleRequest{Id: "role-1"}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return ok on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockCmd.EXPECT().Delete(ctx, "role-1").Return(nil)
		// act
		resp, err := s.sut.DeleteRole(ctx, connect.NewRequest(&iamv1.DeleteRoleRequest{Id: "role-1"}))
		// assert
		assert.NoError(t, err)
		assert.NotNil(t, resp)
	})
}
