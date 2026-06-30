package transport

import (
	"context"
	"errors"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	mock_org_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain/mock"
	iamv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/iam/v1"
)

// ── Organization RPCs ──────────────────────────────────────────────

func TestOrgHandler_CreateOrganization(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_org_domain.MockOrgCommandPort
		mockQry *mock_org_domain.MockOrgQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_org_domain.NewMockOrgCommandPort(ctrl)
		qry := mock_org_domain.NewMockOrgQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when command fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockCmd.EXPECT().CreateOrganization(ctx, gomock.Any()).Return(nil, errors.New("duplicate code"))
		// act
		resp, err := s.sut.CreateOrganization(ctx, connect.NewRequest(&iamv1.CreateOrganizationRequest{Code: "ORG001", Name: "Acme"}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return org on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		org := &domain.Organization{ID: "org-1", Code: "ORG001", Name: "Acme", CreatedAt: now}
		s.mockCmd.EXPECT().CreateOrganization(ctx, gomock.Any()).Return(org, nil)
		// act
		resp, err := s.sut.CreateOrganization(ctx, connect.NewRequest(&iamv1.CreateOrganizationRequest{Code: "ORG001", Name: "Acme"}))
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "org-1", resp.Msg.Organization.Id)
		assert.Equal(t, "ORG001", resp.Msg.Organization.Code)
	})
}

func TestOrgHandler_UpdateOrganization(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_org_domain.MockOrgCommandPort
		mockQry *mock_org_domain.MockOrgQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_org_domain.NewMockOrgCommandPort(ctrl)
		qry := mock_org_domain.NewMockOrgQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when command fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockCmd.EXPECT().UpdateOrganization(ctx, gomock.Any()).Return(nil, errors.New("not found"))
		// act
		resp, err := s.sut.UpdateOrganization(ctx, connect.NewRequest(&iamv1.UpdateOrganizationRequest{Id: "org-1", Name: "Updated"}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return org on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		org := &domain.Organization{ID: "org-1", Code: "ORG001", Name: "Updated", CreatedAt: now}
		s.mockCmd.EXPECT().UpdateOrganization(ctx, gomock.Any()).Return(org, nil)
		// act
		resp, err := s.sut.UpdateOrganization(ctx, connect.NewRequest(&iamv1.UpdateOrganizationRequest{Id: "org-1", Name: "Updated"}))
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "Updated", resp.Msg.Organization.Name)
	})
}

func TestOrgHandler_DeleteOrganization(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_org_domain.MockOrgCommandPort
		mockQry *mock_org_domain.MockOrgQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_org_domain.NewMockOrgCommandPort(ctrl)
		qry := mock_org_domain.NewMockOrgQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when command fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockCmd.EXPECT().DeleteOrganization(ctx, "org-1").Return(nil, errors.New("not found"))
		// act
		resp, err := s.sut.DeleteOrganization(ctx, connect.NewRequest(&iamv1.DeleteOrganizationRequest{Id: "org-1"}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return org on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		org := &domain.Organization{ID: "org-1", Code: "ORG001", Name: "Acme", CreatedAt: now}
		s.mockCmd.EXPECT().DeleteOrganization(ctx, "org-1").Return(org, nil)
		// act
		resp, err := s.sut.DeleteOrganization(ctx, connect.NewRequest(&iamv1.DeleteOrganizationRequest{Id: "org-1"}))
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "org-1", resp.Msg.Organization.Id)
	})
}

func TestOrgHandler_GetOrganization(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_org_domain.MockOrgCommandPort
		mockQry *mock_org_domain.MockOrgQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_org_domain.NewMockOrgCommandPort(ctrl)
		qry := mock_org_domain.NewMockOrgQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQry.EXPECT().GetOrganization(ctx, "org-1").Return(nil, errors.New("not found"))
		// act
		resp, err := s.sut.GetOrganization(ctx, connect.NewRequest(&iamv1.GetOrganizationRequest{Id: "org-1"}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return org on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		org := &domain.Organization{ID: "org-1", Code: "ORG001", Name: "Acme", CreatedAt: now}
		s.mockQry.EXPECT().GetOrganization(ctx, "org-1").Return(org, nil)
		// act
		resp, err := s.sut.GetOrganization(ctx, connect.NewRequest(&iamv1.GetOrganizationRequest{Id: "org-1"}))
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "org-1", resp.Msg.Organization.Id)
	})
}

func TestOrgHandler_ListOrganizations(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_org_domain.MockOrgCommandPort
		mockQry *mock_org_domain.MockOrgQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_org_domain.NewMockOrgCommandPort(ctrl)
		qry := mock_org_domain.NewMockOrgQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQry.EXPECT().ListOrganizations(ctx, gomock.Any()).Return(nil, int64(0), errors.New("db error"))
		// act
		resp, err := s.sut.ListOrganizations(ctx, connect.NewRequest(&iamv1.ListOrganizationsRequest{}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return orgs on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		orgs := []*domain.Organization{
			{ID: "org-1", Code: "ORG001", Name: "Acme", CreatedAt: now},
			{ID: "org-2", Code: "ORG002", Name: "Beta", CreatedAt: now},
		}
		s.mockQry.EXPECT().ListOrganizations(ctx, gomock.Any()).Return(orgs, int64(2), nil)
		// act
		resp, err := s.sut.ListOrganizations(ctx, connect.NewRequest(&iamv1.ListOrganizationsRequest{}))
		// assert
		assert.NoError(t, err)
		assert.Len(t, resp.Msg.Organizations, 2)
		assert.Equal(t, "org-1", resp.Msg.Organizations[0].Id)
	})
}

// ── OrgRole RPCs ──────────────────────────────────────────────────

func TestOrgHandler_CreateOrgRole(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_org_domain.MockOrgCommandPort
		mockQry *mock_org_domain.MockOrgQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_org_domain.NewMockOrgCommandPort(ctrl)
		qry := mock_org_domain.NewMockOrgQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when command fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockCmd.EXPECT().CreateOrgRole(ctx, domain.CreateOrgRoleInput{Name: "Manager", AppID: "app-org", Description: "manages org"}).
			Return(nil, errors.New("duplicate"))
		// act
		resp, err := s.sut.CreateOrgRole(ctx, connect.NewRequest(&iamv1.CreateOrgRoleRequest{Name: "Manager", AppId: "app-org", Description: "manages org"}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return role on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		role := &domain.OrgRole{ID: "role-1", Name: "Manager", AppID: "app-org", CreatedAt: now}
		s.mockCmd.EXPECT().CreateOrgRole(ctx, domain.CreateOrgRoleInput{Name: "Manager", AppID: "app-org", Description: "manages org"}).
			Return(role, nil)
		// act
		resp, err := s.sut.CreateOrgRole(ctx, connect.NewRequest(&iamv1.CreateOrgRoleRequest{Name: "Manager", AppId: "app-org", Description: "manages org"}))
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "role-1", resp.Msg.Role.Id)
		assert.Equal(t, "Manager", resp.Msg.Role.Name)
	})
}

func TestOrgHandler_UpdateOrgRole(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_org_domain.MockOrgCommandPort
		mockQry *mock_org_domain.MockOrgQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_org_domain.NewMockOrgCommandPort(ctrl)
		qry := mock_org_domain.NewMockOrgQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when command fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockCmd.EXPECT().UpdateOrgRole(ctx, gomock.Any()).Return(nil, errors.New("not found"))
		// act
		resp, err := s.sut.UpdateOrgRole(ctx, connect.NewRequest(&iamv1.UpdateOrgRoleRequest{RoleId: "role-1", Name: "Updated"}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return role on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		role := &domain.OrgRole{ID: "role-1", Name: "Updated", AppID: "app-org", CreatedAt: now}
		s.mockCmd.EXPECT().UpdateOrgRole(ctx, gomock.Any()).Return(role, nil)
		// act
		resp, err := s.sut.UpdateOrgRole(ctx, connect.NewRequest(&iamv1.UpdateOrgRoleRequest{RoleId: "role-1", Name: "Updated"}))
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "Updated", resp.Msg.Role.Name)
	})
}

func TestOrgHandler_DeleteOrgRole(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_org_domain.MockOrgCommandPort
		mockQry *mock_org_domain.MockOrgQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_org_domain.NewMockOrgCommandPort(ctrl)
		qry := mock_org_domain.NewMockOrgQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when command fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockCmd.EXPECT().DeleteOrgRole(ctx, "org-1", "role-1").Return(nil, errors.New("not found"))
		// act
		resp, err := s.sut.DeleteOrgRole(ctx, connect.NewRequest(&iamv1.DeleteOrgRoleRequest{OrgId: "org-1", RoleId: "role-1"}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return role on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		role := &domain.OrgRole{ID: "role-1", Name: "Manager", AppID: "app-org", CreatedAt: now}
		s.mockCmd.EXPECT().DeleteOrgRole(ctx, "org-1", "role-1").Return(role, nil)
		// act
		resp, err := s.sut.DeleteOrgRole(ctx, connect.NewRequest(&iamv1.DeleteOrgRoleRequest{OrgId: "org-1", RoleId: "role-1"}))
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "role-1", resp.Msg.Role.Id)
	})
}

func TestOrgHandler_GetOrgRole(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_org_domain.MockOrgCommandPort
		mockQry *mock_org_domain.MockOrgQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_org_domain.NewMockOrgCommandPort(ctrl)
		qry := mock_org_domain.NewMockOrgQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQry.EXPECT().GetOrgRole(ctx, "org-1", "role-1").Return(nil, errors.New("not found"))
		// act
		resp, err := s.sut.GetOrgRole(ctx, connect.NewRequest(&iamv1.GetOrgRoleRequest{OrgId: "org-1", RoleId: "role-1"}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return role on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		role := &domain.OrgRole{ID: "role-1", Name: "Manager", AppID: "app-org", CreatedAt: now}
		s.mockQry.EXPECT().GetOrgRole(ctx, "org-1", "role-1").Return(role, nil)
		// act
		resp, err := s.sut.GetOrgRole(ctx, connect.NewRequest(&iamv1.GetOrgRoleRequest{OrgId: "org-1", RoleId: "role-1"}))
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "role-1", resp.Msg.Role.Id)
	})
}

func TestOrgHandler_ListOrgRoles(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_org_domain.MockOrgCommandPort
		mockQry *mock_org_domain.MockOrgQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_org_domain.NewMockOrgCommandPort(ctrl)
		qry := mock_org_domain.NewMockOrgQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQry.EXPECT().ListOrgRoles(ctx, gomock.Any()).Return(nil, int64(0), errors.New("db error"))
		// act
		resp, err := s.sut.ListOrgRoles(ctx, connect.NewRequest(&iamv1.ListOrgRolesRequest{}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return roles on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		roles := []*domain.OrgRole{
			{ID: "role-1", Name: "Manager", AppID: "app-org", CreatedAt: now},
		}
		s.mockQry.EXPECT().ListOrgRoles(ctx, gomock.Any()).Return(roles, int64(1), nil)
		// act
		resp, err := s.sut.ListOrgRoles(ctx, connect.NewRequest(&iamv1.ListOrgRolesRequest{}))
		// assert
		assert.NoError(t, err)
		assert.Len(t, resp.Msg.Roles, 1)
		assert.Equal(t, "role-1", resp.Msg.Roles[0].Id)
	})
}

// ── OrgMember RPCs ─────────────────────────────────────────────────

func TestOrgHandler_CreateOrgMember(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_org_domain.MockOrgCommandPort
		mockQry *mock_org_domain.MockOrgQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_org_domain.NewMockOrgCommandPort(ctrl)
		qry := mock_org_domain.NewMockOrgQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when command fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockCmd.EXPECT().CreateOrgMember(ctx, gomock.Any()).Return(nil, errors.New("already exists"))
		// act
		resp, err := s.sut.CreateOrgMember(ctx, connect.NewRequest(&iamv1.CreateOrgMemberRequest{OrgId: "org-1", UserId: "user-1", RoleIds: []string{"role-1"}}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return member on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		member := &domain.OrgMember{ID: "mem-1", OrgID: "org-1", UserID: "user-1", RoleIDs: []string{"role-1"}, CreatedAt: now}
		s.mockCmd.EXPECT().CreateOrgMember(ctx, gomock.Any()).Return(member, nil)
		// act
		resp, err := s.sut.CreateOrgMember(ctx, connect.NewRequest(&iamv1.CreateOrgMemberRequest{OrgId: "org-1", UserId: "user-1", RoleIds: []string{"role-1"}}))
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "mem-1", resp.Msg.Member.Id)
		assert.Equal(t, "org-1", resp.Msg.Member.OrgId)
	})
}

func TestOrgHandler_UpdateOrgMember(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_org_domain.MockOrgCommandPort
		mockQry *mock_org_domain.MockOrgQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_org_domain.NewMockOrgCommandPort(ctrl)
		qry := mock_org_domain.NewMockOrgQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when command fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockCmd.EXPECT().UpdateOrgMember(ctx, gomock.Any()).Return(nil, errors.New("not found"))
		// act
		resp, err := s.sut.UpdateOrgMember(ctx, connect.NewRequest(&iamv1.UpdateOrgMemberRequest{OrgId: "org-1", MemberId: "mem-1", RoleIds: []string{"role-2"}}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return member on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		member := &domain.OrgMember{ID: "mem-1", OrgID: "org-1", UserID: "user-1", RoleIDs: []string{"role-2"}, CreatedAt: now}
		s.mockCmd.EXPECT().UpdateOrgMember(ctx, gomock.Any()).Return(member, nil)
		// act
		resp, err := s.sut.UpdateOrgMember(ctx, connect.NewRequest(&iamv1.UpdateOrgMemberRequest{OrgId: "org-1", MemberId: "mem-1", RoleIds: []string{"role-2"}}))
		// assert
		assert.NoError(t, err)
		assert.Equal(t, []string{"role-2"}, resp.Msg.Member.RoleIds)
	})
}

func TestOrgHandler_DeleteOrgMember(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_org_domain.MockOrgCommandPort
		mockQry *mock_org_domain.MockOrgQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_org_domain.NewMockOrgCommandPort(ctrl)
		qry := mock_org_domain.NewMockOrgQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when command fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockCmd.EXPECT().DeleteOrgMember(ctx, "org-1", "mem-1").Return(nil, errors.New("not found"))
		// act
		resp, err := s.sut.DeleteOrgMember(ctx, connect.NewRequest(&iamv1.DeleteOrgMemberRequest{OrgId: "org-1", MemberId: "mem-1"}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return member on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		member := &domain.OrgMember{ID: "mem-1", OrgID: "org-1", UserID: "user-1", RoleIDs: []string{"role-1"}, CreatedAt: now}
		s.mockCmd.EXPECT().DeleteOrgMember(ctx, "org-1", "mem-1").Return(member, nil)
		// act
		resp, err := s.sut.DeleteOrgMember(ctx, connect.NewRequest(&iamv1.DeleteOrgMemberRequest{OrgId: "org-1", MemberId: "mem-1"}))
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "mem-1", resp.Msg.Member.Id)
	})
}

func TestOrgHandler_GetOrgMember(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_org_domain.MockOrgCommandPort
		mockQry *mock_org_domain.MockOrgQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_org_domain.NewMockOrgCommandPort(ctrl)
		qry := mock_org_domain.NewMockOrgQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQry.EXPECT().GetOrgMember(ctx, "org-1", "mem-1").Return(nil, errors.New("not found"))
		// act
		resp, err := s.sut.GetOrgMember(ctx, connect.NewRequest(&iamv1.GetOrgMemberRequest{OrgId: "org-1", MemberId: "mem-1"}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return member on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		member := &domain.OrgMember{ID: "mem-1", OrgID: "org-1", UserID: "user-1", RoleIDs: []string{"role-1"}, CreatedAt: now}
		s.mockQry.EXPECT().GetOrgMember(ctx, "org-1", "mem-1").Return(member, nil)
		// act
		resp, err := s.sut.GetOrgMember(ctx, connect.NewRequest(&iamv1.GetOrgMemberRequest{OrgId: "org-1", MemberId: "mem-1"}))
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "mem-1", resp.Msg.Member.Id)
		assert.Equal(t, "user-1", resp.Msg.Member.UserId)
	})
}

func TestOrgHandler_ListOrgMembers(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_org_domain.MockOrgCommandPort
		mockQry *mock_org_domain.MockOrgQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_org_domain.NewMockOrgCommandPort(ctrl)
		qry := mock_org_domain.NewMockOrgQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQry.EXPECT().ListOrgMembers(ctx, gomock.Any()).Return(nil, int64(0), errors.New("db error"))
		// act
		resp, err := s.sut.ListOrgMembers(ctx, connect.NewRequest(&iamv1.ListOrgMembersRequest{OrgId: "org-1"}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return members on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		members := []*domain.OrgMember{
			{ID: "mem-1", OrgID: "org-1", UserID: "user-1", RoleIDs: []string{"role-1"}, CreatedAt: now},
		}
		s.mockQry.EXPECT().ListOrgMembers(ctx, gomock.Any()).Return(members, int64(1), nil)
		// act
		resp, err := s.sut.ListOrgMembers(ctx, connect.NewRequest(&iamv1.ListOrgMembersRequest{OrgId: "org-1"}))
		// assert
		assert.NoError(t, err)
		assert.Len(t, resp.Msg.Members, 1)
		assert.Equal(t, "mem-1", resp.Msg.Members[0].Id)
	})
}
