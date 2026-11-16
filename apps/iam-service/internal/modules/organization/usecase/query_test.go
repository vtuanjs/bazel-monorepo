package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
	mock_org_repo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestQuery_GetOrganization(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut    *Query
		mockDB *mock_org_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockDB := mock_org_repo.NewMockQuerier(ctrl)
		return &testSuite{
			sut:    &Query{querier: mockDB},
			mockDB: mockDB,
		}
	}

	t.Run("return error when db fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockDB.EXPECT().GetOrganizationByID(ctx, gomock.Any(), orgdb.GetOrganizationByIDParams{ID: "org-1"}).Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.GetOrganization(ctx, "org-1")
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return not found when row is nil", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockDB.EXPECT().GetOrganizationByID(ctx, gomock.Any(), orgdb.GetOrganizationByIDParams{ID: "org-1"}).Return(nil, nil)
		// act
		out, err := s.sut.GetOrganization(ctx, "org-1")
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return organization when found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		row := &orgdb.Organization{ID: "org-1", Name: "Test", Code: "TST"}
		s.mockDB.EXPECT().GetOrganizationByID(ctx, gomock.Any(), orgdb.GetOrganizationByIDParams{ID: "org-1"}).Return(row, nil)
		// act
		out, err := s.sut.GetOrganization(ctx, "org-1")
		// assert
		assert.Nil(t, err)
		assert.Equal(t, "org-1", out.ID)
		assert.Equal(t, "Test", out.Name)
	})
}

func TestQuery_ListOrganizations(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut    *Query
		mockDB *mock_org_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockDB := mock_org_repo.NewMockQuerier(ctrl)
		return &testSuite{
			sut:    &Query{querier: mockDB},
			mockDB: mockDB,
		}
	}

	t.Run("return error when ListOrganizations fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.ListOrganizationsInput{Offset: 0, Limit: 10}
		s.mockDB.EXPECT().ListOrganizations(ctx, gomock.Any(), orgdb.ListOrganizationsParams{Limit: 10, Offset: 0}).Return(nil, errors.New("db error"))
		// act
		rows, total, err := s.sut.ListOrganizations(ctx, in)
		// assert
		assert.Nil(t, rows)
		assert.Zero(t, total)
		assert.Error(t, err)
	})

	t.Run("return error when CountOrganizations fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.ListOrganizationsInput{Offset: 0, Limit: 10}
		s.mockDB.EXPECT().ListOrganizations(ctx, gomock.Any(), orgdb.ListOrganizationsParams{Limit: 10, Offset: 0}).Return([]orgdb.Organization{{ID: "org-1"}}, nil)
		s.mockDB.EXPECT().CountOrganizations(ctx, gomock.Any()).Return(int64(0), errors.New("db error"))
		// act
		rows, total, err := s.sut.ListOrganizations(ctx, in)
		// assert
		assert.Nil(t, rows)
		assert.Zero(t, total)
		assert.Error(t, err)
	})

	t.Run("return list when fetched successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.ListOrganizationsInput{Offset: 0, Limit: 10}
		dbRows := []orgdb.Organization{{ID: "org-1"}, {ID: "org-2"}}
		s.mockDB.EXPECT().ListOrganizations(ctx, gomock.Any(), orgdb.ListOrganizationsParams{Limit: 10, Offset: 0}).Return(dbRows, nil)
		s.mockDB.EXPECT().CountOrganizations(ctx, gomock.Any()).Return(int64(2), nil)
		// act
		rows, total, err := s.sut.ListOrganizations(ctx, in)
		// assert
		assert.Nil(t, err)
		assert.Len(t, rows, 2)
		assert.Equal(t, int64(2), total)
	})
}

func TestQuery_GetOrgRole(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut    *Query
		mockDB *mock_org_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockDB := mock_org_repo.NewMockQuerier(ctrl)
		return &testSuite{
			sut:    &Query{querier: mockDB},
			mockDB: mockDB,
		}
	}

	t.Run("return error when db fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockDB.EXPECT().GetOrgRoleByID(ctx, gomock.Any(), orgdb.GetOrgRoleByIDParams{ID: "role-1"}).Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.GetOrgRole(ctx, "org-1", "role-1")
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return not found when row is nil", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockDB.EXPECT().GetOrgRoleByID(ctx, gomock.Any(), orgdb.GetOrgRoleByIDParams{ID: "role-1"}).Return(nil, nil)
		// act
		out, err := s.sut.GetOrgRole(ctx, "org-1", "role-1")
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return role when found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		row := &orgdb.Role{ID: "role-1", Name: "Admin"}
		s.mockDB.EXPECT().GetOrgRoleByID(ctx, gomock.Any(), orgdb.GetOrgRoleByIDParams{ID: "role-1"}).Return(row, nil)
		// act
		out, err := s.sut.GetOrgRole(ctx, "org-1", "role-1")
		// assert
		assert.Nil(t, err)
		assert.Equal(t, "role-1", out.ID)
		assert.Equal(t, "Admin", out.Name)
	})
}

func TestQuery_ListOrgRoles(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut    *Query
		mockDB *mock_org_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockDB := mock_org_repo.NewMockQuerier(ctrl)
		return &testSuite{
			sut:    &Query{querier: mockDB},
			mockDB: mockDB,
		}
	}

	t.Run("return error when ListOrgRoles fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.ListOrgRolesInput{Offset: 0, Limit: 10}
		s.mockDB.EXPECT().ListOrgRoles(ctx, gomock.Any(), orgdb.ListOrgRolesParams{Limit: 10, Offset: 0}).Return(nil, errors.New("db error"))
		// act
		rows, total, err := s.sut.ListOrgRoles(ctx, in)
		// assert
		assert.Nil(t, rows)
		assert.Zero(t, total)
		assert.Error(t, err)
	})

	t.Run("return error when CountOrgRoles fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.ListOrgRolesInput{Offset: 0, Limit: 10}
		s.mockDB.EXPECT().ListOrgRoles(ctx, gomock.Any(), orgdb.ListOrgRolesParams{Limit: 10, Offset: 0}).Return([]orgdb.Role{{ID: "role-1"}}, nil)
		s.mockDB.EXPECT().CountOrgRoles(ctx, gomock.Any()).Return(int64(0), errors.New("db error"))
		// act
		rows, total, err := s.sut.ListOrgRoles(ctx, in)
		// assert
		assert.Nil(t, rows)
		assert.Zero(t, total)
		assert.Error(t, err)
	})

	t.Run("return list when fetched successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.ListOrgRolesInput{Offset: 0, Limit: 10}
		dbRows := []orgdb.Role{{ID: "role-1"}}
		s.mockDB.EXPECT().ListOrgRoles(ctx, gomock.Any(), orgdb.ListOrgRolesParams{Limit: 10, Offset: 0}).Return(dbRows, nil)
		s.mockDB.EXPECT().CountOrgRoles(ctx, gomock.Any()).Return(int64(1), nil)
		// act
		rows, total, err := s.sut.ListOrgRoles(ctx, in)
		// assert
		assert.Nil(t, err)
		assert.Len(t, rows, 1)
		assert.Equal(t, int64(1), total)
	})
}

func TestQuery_GetOrgMember(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut    *Query
		mockDB *mock_org_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockDB := mock_org_repo.NewMockQuerier(ctrl)
		return &testSuite{
			sut:    &Query{querier: mockDB},
			mockDB: mockDB,
		}
	}

	t.Run("return error when db fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockDB.EXPECT().GetOrgMemberByID(ctx, gomock.Any(), orgdb.GetOrgMemberByIDParams{ID: "member-1", OrgID: "org-1"}).Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.GetOrgMember(ctx, "org-1", "member-1")
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return not found when row is nil", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockDB.EXPECT().GetOrgMemberByID(ctx, gomock.Any(), orgdb.GetOrgMemberByIDParams{ID: "member-1", OrgID: "org-1"}).Return(nil, nil)
		// act
		out, err := s.sut.GetOrgMember(ctx, "org-1", "member-1")
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return error when listing role ids fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		row := &orgdb.OrgMember{ID: "member-1", OrgID: "org-1", UserID: "user-1"}
		s.mockDB.EXPECT().GetOrgMemberByID(ctx, gomock.Any(), orgdb.GetOrgMemberByIDParams{ID: "member-1", OrgID: "org-1"}).Return(row, nil)
		s.mockDB.EXPECT().ListRoleIDsByMember(ctx, gomock.Any(), orgdb.ListRoleIDsByMemberParams{OrgMemberID: "member-1"}).Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.GetOrgMember(ctx, "org-1", "member-1")
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return member with role ids when found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		row := &orgdb.OrgMember{ID: "member-1", OrgID: "org-1", UserID: "user-1"}
		s.mockDB.EXPECT().GetOrgMemberByID(ctx, gomock.Any(), orgdb.GetOrgMemberByIDParams{ID: "member-1", OrgID: "org-1"}).Return(row, nil)
		s.mockDB.EXPECT().ListRoleIDsByMember(ctx, gomock.Any(), orgdb.ListRoleIDsByMemberParams{OrgMemberID: "member-1"}).Return([]string{"role-1", "role-2"}, nil)
		// act
		out, err := s.sut.GetOrgMember(ctx, "org-1", "member-1")
		// assert
		assert.Nil(t, err)
		assert.Equal(t, "member-1", out.ID)
		assert.Equal(t, "user-1", out.UserID)
		assert.Equal(t, []string{"role-1", "role-2"}, out.RoleIDs)
	})
}

func TestQuery_ListOrgMembers(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut    *Query
		mockDB *mock_org_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockDB := mock_org_repo.NewMockQuerier(ctrl)
		return &testSuite{
			sut:    &Query{querier: mockDB},
			mockDB: mockDB,
		}
	}

	t.Run("return error when ListOrgMembers fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.ListOrgMembersInput{OrgID: "org-1", Offset: 0, Limit: 10}
		s.mockDB.EXPECT().ListOrgMembers(ctx, gomock.Any(), orgdb.ListOrgMembersParams{OrgID: "org-1", Limit: 10, Offset: 0}).Return(nil, errors.New("db error"))
		// act
		rows, total, err := s.sut.ListOrgMembers(ctx, in)
		// assert
		assert.Nil(t, rows)
		assert.Zero(t, total)
		assert.Error(t, err)
	})

	t.Run("return error when CountOrgMembers fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.ListOrgMembersInput{OrgID: "org-1", Offset: 0, Limit: 10}
		s.mockDB.EXPECT().ListOrgMembers(ctx, gomock.Any(), orgdb.ListOrgMembersParams{OrgID: "org-1", Limit: 10, Offset: 0}).Return([]orgdb.ListOrgMembersRow{{ID: "member-1"}}, nil)
		s.mockDB.EXPECT().CountOrgMembers(ctx, gomock.Any(), orgdb.CountOrgMembersParams{OrgID: "org-1"}).Return(int64(0), errors.New("db error"))
		// act
		rows, total, err := s.sut.ListOrgMembers(ctx, in)
		// assert
		assert.Nil(t, rows)
		assert.Zero(t, total)
		assert.Error(t, err)
	})

	t.Run("return error when listing role ids fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.ListOrgMembersInput{OrgID: "org-1", Offset: 0, Limit: 10}
		dbRows := []orgdb.ListOrgMembersRow{{ID: "member-1", OrgID: "org-1"}}
		s.mockDB.EXPECT().ListOrgMembers(ctx, gomock.Any(), orgdb.ListOrgMembersParams{OrgID: "org-1", Limit: 10, Offset: 0}).Return(dbRows, nil)
		s.mockDB.EXPECT().CountOrgMembers(ctx, gomock.Any(), orgdb.CountOrgMembersParams{OrgID: "org-1"}).Return(int64(1), nil)
		s.mockDB.EXPECT().ListRoleIDsByMember(ctx, gomock.Any(), orgdb.ListRoleIDsByMemberParams{OrgMemberID: "member-1"}).Return(nil, errors.New("db error"))
		// act
		rows, total, err := s.sut.ListOrgMembers(ctx, in)
		// assert
		assert.Nil(t, rows)
		assert.Zero(t, total)
		assert.Error(t, err)
	})

	t.Run("return list with role ids when fetched successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.ListOrgMembersInput{OrgID: "org-1", Offset: 0, Limit: 10}
		dbRows := []orgdb.ListOrgMembersRow{{ID: "member-1", OrgID: "org-1", UserEmail: "a@b.com", UserName: "A B"}}
		s.mockDB.EXPECT().ListOrgMembers(ctx, gomock.Any(), orgdb.ListOrgMembersParams{OrgID: "org-1", Limit: 10, Offset: 0}).Return(dbRows, nil)
		s.mockDB.EXPECT().CountOrgMembers(ctx, gomock.Any(), orgdb.CountOrgMembersParams{OrgID: "org-1"}).Return(int64(1), nil)
		s.mockDB.EXPECT().ListRoleIDsByMember(ctx, gomock.Any(), orgdb.ListRoleIDsByMemberParams{OrgMemberID: "member-1"}).Return([]string{"role-1"}, nil)
		// act
		rows, total, err := s.sut.ListOrgMembers(ctx, in)
		// assert
		assert.Nil(t, err)
		assert.Len(t, rows, 1)
		assert.Equal(t, int64(1), total)
		assert.Equal(t, []string{"role-1"}, rows[0].RoleIDs)
		assert.Equal(t, "a@b.com", rows[0].Email)
		assert.Equal(t, "A B", rows[0].Name)
	})
}
