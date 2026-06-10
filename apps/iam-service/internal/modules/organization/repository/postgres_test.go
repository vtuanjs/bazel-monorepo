package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
	mock_org_repo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestOrgRepo_GetOrganizationByIDForCmd(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *orgRepo
		mockQ *mock_org_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		q := mock_org_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &orgRepo{db: nil, q: q}, mockQ: q}
	}

	t.Run("return error when querier fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetOrganizationByIDForCmd(ctx, gomock.Any(), orgdb.GetOrganizationByIDForCmdParams{ID: "org-1"}).
			Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.GetOrganizationByIDForCmd(ctx, "org-1")
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return not found when row is nil", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetOrganizationByIDForCmd(ctx, gomock.Any(), orgdb.GetOrganizationByIDForCmdParams{ID: "org-1"}).
			Return(nil, nil)
		// act
		out, err := s.sut.GetOrganizationByIDForCmd(ctx, "org-1")
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return organization on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		row := &orgdb.Organization{ID: "org-1", Code: "ORG001", Name: "Acme", CreatedAt: now}
		s.mockQ.EXPECT().GetOrganizationByIDForCmd(ctx, gomock.Any(), orgdb.GetOrganizationByIDForCmdParams{ID: "org-1"}).
			Return(row, nil)
		// act
		out, err := s.sut.GetOrganizationByIDForCmd(ctx, "org-1")
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "org-1", out.ID)
		assert.Equal(t, "ORG001", out.Code)
		assert.Equal(t, "Acme", out.Name)
	})
}

func TestOrgRepo_SaveOrganization(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *orgRepo
		mockQ *mock_org_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		q := mock_org_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &orgRepo{db: nil, q: q}, mockQ: q}
	}

	t.Run("return error when querier fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().SaveOrganization(ctx, gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.SaveOrganization(ctx, &domain.Organization{ID: "org-1", Code: "ORG001", Name: "Acme"})
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return organization on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		row := &orgdb.Organization{ID: "org-1", Code: "ORG001", Name: "Acme", CreatedAt: now}
		s.mockQ.EXPECT().SaveOrganization(ctx, gomock.Any(), gomock.Any()).Return(row, nil)
		// act
		out, err := s.sut.SaveOrganization(ctx, &domain.Organization{ID: "org-1", Code: "ORG001", Name: "Acme"})
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "org-1", out.ID)
		assert.Equal(t, "ORG001", out.Code)
	})
}

func TestOrgRepo_GetOrgRoleByIDForCmd(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *orgRepo
		mockQ *mock_org_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		q := mock_org_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &orgRepo{db: nil, q: q}, mockQ: q}
	}

	t.Run("return error when querier fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetOrgRoleByIDForCmd(ctx, gomock.Any(), orgdb.GetOrgRoleByIDForCmdParams{ID: "role-1"}).
			Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.GetOrgRoleByIDForCmd(ctx, "role-1")
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return not found when row is nil", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetOrgRoleByIDForCmd(ctx, gomock.Any(), orgdb.GetOrgRoleByIDForCmdParams{ID: "role-1"}).
			Return(nil, nil)
		// act
		out, err := s.sut.GetOrgRoleByIDForCmd(ctx, "role-1")
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return org role on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		row := &orgdb.Role{ID: "role-1", Name: "Manager", Group: "ORG", CreatedAt: now}
		s.mockQ.EXPECT().GetOrgRoleByIDForCmd(ctx, gomock.Any(), orgdb.GetOrgRoleByIDForCmdParams{ID: "role-1"}).
			Return(row, nil)
		// act
		out, err := s.sut.GetOrgRoleByIDForCmd(ctx, "role-1")
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "role-1", out.ID)
		assert.Equal(t, "Manager", out.Name)
	})
}

func TestOrgRepo_SaveOrgRole(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *orgRepo
		mockQ *mock_org_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		q := mock_org_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &orgRepo{db: nil, q: q}, mockQ: q}
	}

	t.Run("return error when querier fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().SaveOrgRole(ctx, gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.SaveOrgRole(ctx, &domain.OrgRole{ID: "role-1", Name: "Manager", Group: "ORG"})
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return duplicate error on unique violation", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().SaveOrgRole(ctx, gomock.Any(), gomock.Any()).
			Return(nil, &pgconn.PgError{Code: "23505"})
		// act
		out, err := s.sut.SaveOrgRole(ctx, &domain.OrgRole{ID: "role-1", Name: "Manager", Group: "ORG"})
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsDuplicateError(err))
	})

	t.Run("return org role on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		row := &orgdb.Role{ID: "role-1", Name: "Manager", Group: "ORG", CreatedAt: now}
		s.mockQ.EXPECT().SaveOrgRole(ctx, gomock.Any(), gomock.Any()).Return(row, nil)
		// act
		out, err := s.sut.SaveOrgRole(ctx, &domain.OrgRole{ID: "role-1", Name: "Manager", Group: "ORG"})
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "role-1", out.ID)
		assert.Equal(t, "Manager", out.Name)
	})
}

func TestOrgRepo_GetOrgMemberByIDForCmd(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *orgRepo
		mockQ *mock_org_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		q := mock_org_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &orgRepo{db: nil, q: q}, mockQ: q}
	}

	t.Run("return error when querier fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetOrgMemberByIDForCmd(ctx, gomock.Any(), orgdb.GetOrgMemberByIDForCmdParams{ID: "mem-1"}).
			Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.GetOrgMemberByIDForCmd(ctx, "mem-1")
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return not found when row is nil", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetOrgMemberByIDForCmd(ctx, gomock.Any(), orgdb.GetOrgMemberByIDForCmdParams{ID: "mem-1"}).
			Return(nil, nil)
		// act
		out, err := s.sut.GetOrgMemberByIDForCmd(ctx, "mem-1")
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return org member on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		row := &orgdb.OrgMember{ID: "mem-1", OrgID: "org-1", UserID: "user-1", RoleID: "role-1", CreatedAt: now}
		s.mockQ.EXPECT().GetOrgMemberByIDForCmd(ctx, gomock.Any(), orgdb.GetOrgMemberByIDForCmdParams{ID: "mem-1"}).
			Return(row, nil)
		// act
		out, err := s.sut.GetOrgMemberByIDForCmd(ctx, "mem-1")
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "mem-1", out.ID)
		assert.Equal(t, "org-1", out.OrgID)
		assert.Equal(t, "user-1", out.UserID)
	})
}

func TestOrgRepo_SaveOrgMember(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *orgRepo
		mockQ *mock_org_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		q := mock_org_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &orgRepo{db: nil, q: q}, mockQ: q}
	}

	t.Run("return error when querier fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().SaveOrgMember(ctx, gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.SaveOrgMember(ctx, &domain.OrgMember{ID: "mem-1", OrgID: "org-1", UserID: "user-1", RoleID: "role-1"})
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return duplicate error on unique violation", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().SaveOrgMember(ctx, gomock.Any(), gomock.Any()).
			Return(nil, &pgconn.PgError{Code: "23505"})
		// act
		out, err := s.sut.SaveOrgMember(ctx, &domain.OrgMember{ID: "mem-1", OrgID: "org-1", UserID: "user-1", RoleID: "role-1"})
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsDuplicateError(err))
	})

	t.Run("return org member on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		row := &orgdb.OrgMember{ID: "mem-1", OrgID: "org-1", UserID: "user-1", RoleID: "role-1", CreatedAt: now}
		s.mockQ.EXPECT().SaveOrgMember(ctx, gomock.Any(), gomock.Any()).Return(row, nil)
		// act
		out, err := s.sut.SaveOrgMember(ctx, &domain.OrgMember{ID: "mem-1", OrgID: "org-1", UserID: "user-1", RoleID: "role-1"})
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "mem-1", out.ID)
		assert.Equal(t, "org-1", out.OrgID)
	})
}
