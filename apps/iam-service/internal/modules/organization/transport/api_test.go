package transport

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	mock_org_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain/mock"
	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
	mock_org_repo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/mock"
	"github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/usecase"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
	iamv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/iam/v1"
)

// The handler runs on the real usecases; only the repository and querier are
// mocked. ctx carries a stub tx so query reads resolve a DB without a pool.

type testSuite struct {
	sut      *Handler
	mockRepo *mock_org_domain.MockOrgRepository
	mockQ    *mock_org_repo.MockQuerier
}

func newSuite(ctrl *gomock.Controller) *testSuite {
	repo := mock_org_domain.NewMockOrgRepository(ctrl)
	q := mock_org_repo.NewMockQuerier(ctrl)
	h := NewHandler(usecase.NewCommand(nil, repo), usecase.NewQuery(nil, q))
	return &testSuite{sut: h, mockRepo: repo, mockQ: q}
}

func newCtx(t *testing.T) context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	t.Cleanup(cancel)
	return testutil.StubTxCtx(ctx)
}

// applyMutate stands in for RetryUpdate*: it runs the usecase's mutateFn on
// the stored aggregate and returns the mutated value.
func applyMutate[T any](stored *T) func(context.Context, string, func(*T) error) (*T, error) {
	return func(_ context.Context, _ string, fn func(*T) error) (*T, error) {
		if err := fn(stored); err != nil {
			return nil, err
		}
		return stored, nil
	}
}

func notFound(key string) error { return errs.NewNotFoundError(key, "not found", nil) }

func dbErr() error { return errs.NewInternalError("DB_ERROR", "db error", nil) }

// ── Apps ───────────────────────────────────────────────────────────

func TestOrgHandler_ListApps(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.ListAppsRequest{})

	t.Run("return internal error when query fails", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().ListApps(gomock.Any(), gomock.Any()).Return(nil, dbErr())
		// act
		resp, err := s.sut.ListApps(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeInternal, connect.CodeOf(err))
	})

	t.Run("return apps on success", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		desc := "Warehouse"
		s.mockQ.EXPECT().ListApps(gomock.Any(), gomock.Any()).
			Return([]orgdb.ListAppsRow{{ID: "WMS", Description: &desc}}, nil)
		// act
		resp, err := s.sut.ListApps(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Len(t, resp.Msg.Apps, 1)
		assert.Equal(t, "WMS", resp.Msg.Apps[0].Id)
		assert.Equal(t, "Warehouse", resp.Msg.Apps[0].Description)
	})
}

// ── Organization ───────────────────────────────────────────────────

func TestOrgHandler_CreateOrganization(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.CreateOrganizationRequest{Code: "ORG001", Name: "Acme"})

	t.Run("return already exists when code is taken", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRepo.EXPECT().InsertOrganization(gomock.Any(), gomock.Any()).
			Return(nil, errs.NewDuplicateError("ORGANIZATION_ALREADY_EXISTS", "duplicate code", nil))
		// act
		resp, err := s.sut.CreateOrganization(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeAlreadyExists, connect.CodeOf(err))
	})

	t.Run("return org on success", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRepo.EXPECT().InsertOrganization(gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ context.Context, o *domain.Organization) (*domain.Organization, error) {
				saved := *o
				saved.ID = "org-1"
				return &saved, nil
			})
		// act
		resp, err := s.sut.CreateOrganization(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "org-1", resp.Msg.Organization.Id)
		assert.Equal(t, "ORG001", resp.Msg.Organization.Code)
		assert.Equal(t, "Acme", resp.Msg.Organization.Name)
	})
}

func TestOrgHandler_UpdateOrganization(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.UpdateOrganizationRequest{Id: "org-1", Name: "Updated"})

	t.Run("return not found when org does not exist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRepo.EXPECT().RetryUpdateOrganization(gomock.Any(), "org-1", gomock.Any()).
			Return(nil, notFound("ORGANIZATION_NOT_FOUND"))
		// act
		resp, err := s.sut.UpdateOrganization(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	})

	t.Run("return org on success", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRepo.EXPECT().RetryUpdateOrganization(gomock.Any(), "org-1", gomock.Any()).
			DoAndReturn(applyMutate(&domain.Organization{ID: "org-1", Name: "Old"}))
		// act
		resp, err := s.sut.UpdateOrganization(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "Updated", resp.Msg.Organization.Name)
	})
}

func TestOrgHandler_DeleteOrganization(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.DeleteOrganizationRequest{Id: "org-1"})

	t.Run("return not found when org does not exist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRepo.EXPECT().RetryUpdateOrganization(gomock.Any(), "org-1", gomock.Any()).
			Return(nil, notFound("ORGANIZATION_NOT_FOUND"))
		// act
		resp, err := s.sut.DeleteOrganization(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	})

	t.Run("return org on success", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRepo.EXPECT().RetryUpdateOrganization(gomock.Any(), "org-1", gomock.Any()).
			DoAndReturn(applyMutate(&domain.Organization{ID: "org-1"}))
		// act
		resp, err := s.sut.DeleteOrganization(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "org-1", resp.Msg.Organization.Id)
	})
}

func TestOrgHandler_GetOrganization(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.GetOrganizationRequest{Id: "org-1"})

	t.Run("return not found when org does not exist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().GetOrganizationByID(gomock.Any(), gomock.Any(), orgdb.GetOrganizationByIDParams{ID: "org-1"}).
			Return(nil, nil)
		// act
		resp, err := s.sut.GetOrganization(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	})

	t.Run("return org on success", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		meta := []byte(`{"k":"v"}`)
		s.mockQ.EXPECT().GetOrganizationByID(gomock.Any(), gomock.Any(), orgdb.GetOrganizationByIDParams{ID: "org-1"}).
			Return(&orgdb.Organization{ID: "org-1", Code: "ORG001", Metadata: &meta, Apps: []string{"WMS"}}, nil)
		// act
		resp, err := s.sut.GetOrganization(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "org-1", resp.Msg.Organization.Id)
		assert.Equal(t, `{"k":"v"}`, resp.Msg.Organization.Metadata)
		assert.Equal(t, []string{"WMS"}, resp.Msg.Organization.Apps)
	})
}

func TestOrgHandler_ListOrganizations(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.ListOrganizationsRequest{})

	t.Run("return internal error when query fails", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().ListOrganizations(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, dbErr())
		// act
		resp, err := s.sut.ListOrganizations(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeInternal, connect.CodeOf(err))
	})

	t.Run("return orgs on success", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().ListOrganizations(gomock.Any(), gomock.Any(), gomock.Any()).
			Return([]orgdb.Organization{{ID: "org-1"}, {ID: "org-2"}}, nil)
		s.mockQ.EXPECT().CountOrganizations(gomock.Any(), gomock.Any()).Return(int64(2), nil)
		// act
		resp, err := s.sut.ListOrganizations(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Len(t, resp.Msg.Organizations, 2)
		assert.Equal(t, "org-1", resp.Msg.Organizations[0].Id)
		assert.Equal(t, []string{}, resp.Msg.Organizations[0].Apps)
	})
}

// ── OrgRole ────────────────────────────────────────────────────────

func TestOrgHandler_CreateOrgRole(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.CreateOrgRoleRequest{Name: "Manager", AppId: "WMS"})

	t.Run("return already exists when name is taken", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRepo.EXPECT().InsertOrgRole(gomock.Any(), gomock.Any()).
			Return(nil, errs.NewDuplicateError("ORG_ROLE_ALREADY_EXISTS", "duplicate", nil))
		// act
		resp, err := s.sut.CreateOrgRole(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeAlreadyExists, connect.CodeOf(err))
	})

	t.Run("return role on success", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRepo.EXPECT().InsertOrgRole(gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ context.Context, r *domain.OrgRole) (*domain.OrgRole, error) {
				saved := *r
				saved.ID = "role-1"
				return &saved, nil
			})
		// act
		resp, err := s.sut.CreateOrgRole(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "role-1", resp.Msg.Role.Id)
		assert.Equal(t, "Manager", resp.Msg.Role.Name)
		assert.Equal(t, "WMS", resp.Msg.Role.AppId)
	})
}

func TestOrgHandler_UpdateOrgRole(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.UpdateOrgRoleRequest{RoleId: "role-1", Name: "Updated"})

	t.Run("return not found when role does not exist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRepo.EXPECT().RetryUpdateOrgRole(gomock.Any(), "role-1", gomock.Any()).
			Return(nil, notFound("ORG_ROLE_NOT_FOUND"))
		// act
		resp, err := s.sut.UpdateOrgRole(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	})

	t.Run("return role on success", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRepo.EXPECT().RetryUpdateOrgRole(gomock.Any(), "role-1", gomock.Any()).
			DoAndReturn(applyMutate(&domain.OrgRole{ID: "role-1", Name: "Old"}))
		// act
		resp, err := s.sut.UpdateOrgRole(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "Updated", resp.Msg.Role.Name)
	})
}

func TestOrgHandler_DeleteOrgRole(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.DeleteOrgRoleRequest{OrgId: "org-1", RoleId: "role-1"})

	t.Run("return not found when role does not exist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRepo.EXPECT().RetryUpdateOrgRole(gomock.Any(), "role-1", gomock.Any()).
			Return(nil, notFound("ORG_ROLE_NOT_FOUND"))
		// act
		resp, err := s.sut.DeleteOrgRole(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	})

	t.Run("return role on success", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRepo.EXPECT().RetryUpdateOrgRole(gomock.Any(), "role-1", gomock.Any()).
			DoAndReturn(applyMutate(&domain.OrgRole{ID: "role-1"}))
		// act
		resp, err := s.sut.DeleteOrgRole(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "role-1", resp.Msg.Role.Id)
	})
}

func TestOrgHandler_GetOrgRole(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.GetOrgRoleRequest{OrgId: "org-1", RoleId: "role-1"})

	t.Run("return not found when role does not exist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().GetOrgRoleByID(gomock.Any(), gomock.Any(), orgdb.GetOrgRoleByIDParams{ID: "role-1"}).
			Return(nil, nil)
		// act
		resp, err := s.sut.GetOrgRole(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	})

	t.Run("return role on success", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().GetOrgRoleByID(gomock.Any(), gomock.Any(), orgdb.GetOrgRoleByIDParams{ID: "role-1"}).
			Return(&orgdb.Role{ID: "role-1", Name: "Manager"}, nil)
		// act
		resp, err := s.sut.GetOrgRole(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "role-1", resp.Msg.Role.Id)
		assert.Equal(t, "Manager", resp.Msg.Role.Name)
	})
}

func TestOrgHandler_ListOrgRoles(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.ListOrgRolesRequest{})

	t.Run("return internal error when query fails", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().ListOrgRoles(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, dbErr())
		// act
		resp, err := s.sut.ListOrgRoles(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeInternal, connect.CodeOf(err))
	})

	t.Run("return roles on success", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().ListOrgRoles(gomock.Any(), gomock.Any(), gomock.Any()).
			Return([]orgdb.Role{{ID: "role-1"}}, nil)
		s.mockQ.EXPECT().CountOrgRoles(gomock.Any(), gomock.Any()).Return(int64(1), nil)
		// act
		resp, err := s.sut.ListOrgRoles(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Len(t, resp.Msg.Roles, 1)
		assert.Equal(t, "role-1", resp.Msg.Roles[0].Id)
	})
}

// ── OrgMember ──────────────────────────────────────────────────────

func TestOrgHandler_CreateOrgMember(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.CreateOrgMemberRequest{OrgId: "org-1", UserId: "user-1", RoleIds: []string{"role-1"}})

	t.Run("return already exists when member exists", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRepo.EXPECT().InsertOrgMember(gomock.Any(), gomock.Any()).
			Return(nil, errs.NewDuplicateError("MEMBER_ALREADY_EXISTS", "member already exists", nil))
		// act
		resp, err := s.sut.CreateOrgMember(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeAlreadyExists, connect.CodeOf(err))
	})

	t.Run("return member on success", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRepo.EXPECT().InsertOrgMember(gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ context.Context, m *domain.OrgMember) (*domain.OrgMember, error) {
				saved := *m
				saved.ID = "mem-1"
				return &saved, nil
			})
		// act
		resp, err := s.sut.CreateOrgMember(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "mem-1", resp.Msg.Member.Id)
		assert.Equal(t, "org-1", resp.Msg.Member.OrgId)
		assert.Equal(t, []string{"role-1"}, resp.Msg.Member.RoleIds)
	})
}

func TestOrgHandler_UpdateOrgMember(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.UpdateOrgMemberRequest{OrgId: "org-1", MemberId: "mem-1", RoleIds: []string{"role-2"}})

	t.Run("return not found when member does not exist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRepo.EXPECT().RetryUpdateOrgMember(gomock.Any(), "mem-1", gomock.Any()).
			Return(nil, notFound("ORG_MEMBER_NOT_FOUND"))
		// act
		resp, err := s.sut.UpdateOrgMember(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	})

	t.Run("return member on success", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRepo.EXPECT().RetryUpdateOrgMember(gomock.Any(), "mem-1", gomock.Any()).
			DoAndReturn(applyMutate(&domain.OrgMember{ID: "mem-1", RoleIDs: []string{"role-1"}}))
		// act
		resp, err := s.sut.UpdateOrgMember(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, []string{"role-2"}, resp.Msg.Member.RoleIds)
	})
}

func TestOrgHandler_DeleteOrgMember(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.DeleteOrgMemberRequest{OrgId: "org-1", MemberId: "mem-1"})

	t.Run("return not found when member does not exist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRepo.EXPECT().RetryUpdateOrgMember(gomock.Any(), "mem-1", gomock.Any()).
			Return(nil, notFound("ORG_MEMBER_NOT_FOUND"))
		// act
		resp, err := s.sut.DeleteOrgMember(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	})

	t.Run("return member on success", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRepo.EXPECT().RetryUpdateOrgMember(gomock.Any(), "mem-1", gomock.Any()).
			DoAndReturn(applyMutate(&domain.OrgMember{ID: "mem-1"}))
		// act
		resp, err := s.sut.DeleteOrgMember(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "mem-1", resp.Msg.Member.Id)
	})
}

func TestOrgHandler_GetOrgMember(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.GetOrgMemberRequest{OrgId: "org-1", MemberId: "mem-1"})
	params := orgdb.GetOrgMemberByIDParams{ID: "mem-1", OrgID: "org-1"}

	t.Run("return not found when member does not exist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().GetOrgMemberByID(gomock.Any(), gomock.Any(), params).Return(nil, nil)
		// act
		resp, err := s.sut.GetOrgMember(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	})

	t.Run("return member on success", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().GetOrgMemberByID(gomock.Any(), gomock.Any(), params).
			Return(&orgdb.OrgMember{ID: "mem-1", OrgID: "org-1", UserID: "user-1"}, nil)
		s.mockQ.EXPECT().ListRoleIDsByMember(gomock.Any(), gomock.Any(), orgdb.ListRoleIDsByMemberParams{OrgMemberID: "mem-1"}).
			Return([]string{"role-1"}, nil)
		// act
		resp, err := s.sut.GetOrgMember(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "mem-1", resp.Msg.Member.Id)
		assert.Equal(t, "user-1", resp.Msg.Member.UserId)
		assert.Equal(t, []string{"role-1"}, resp.Msg.Member.RoleIds)
	})
}

func TestOrgHandler_ListOrgMembers(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.ListOrgMembersRequest{OrgId: "org-1"})

	t.Run("return internal error when query fails", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().ListOrgMembers(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, dbErr())
		// act
		resp, err := s.sut.ListOrgMembers(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeInternal, connect.CodeOf(err))
	})

	t.Run("return members on success", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().ListOrgMembers(gomock.Any(), gomock.Any(), gomock.Any()).
			Return([]orgdb.ListOrgMembersRow{{ID: "mem-1", OrgID: "org-1", UserEmail: "a@b.c", UserName: "A"}}, nil)
		s.mockQ.EXPECT().CountOrgMembers(gomock.Any(), gomock.Any(), orgdb.CountOrgMembersParams{OrgID: "org-1"}).
			Return(int64(1), nil)
		s.mockQ.EXPECT().ListRoleIDsByMember(gomock.Any(), gomock.Any(), orgdb.ListRoleIDsByMemberParams{OrgMemberID: "mem-1"}).
			Return([]string{"role-1"}, nil)
		// act
		resp, err := s.sut.ListOrgMembers(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Len(t, resp.Msg.Members, 1)
		assert.Equal(t, "mem-1", resp.Msg.Members[0].Id)
		assert.Equal(t, "a@b.c", resp.Msg.Members[0].Email)
		assert.Equal(t, []string{"role-1"}, resp.Msg.Members[0].RoleIds)
	})
}
