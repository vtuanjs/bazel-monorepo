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
	mock_db "github.com/vtuanjsorg/monorepo/libs/go/database/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func TestOrgRepo_GetOrganizationByID(t *testing.T) {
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
		s.mockQ.EXPECT().GetOrganizationByID(ctx, gomock.Any(), orgdb.GetOrganizationByIDParams{ID: "org-1"}).
			Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.GetOrganizationByID(ctx, "org-1")
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return not found when row is nil", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetOrganizationByID(ctx, gomock.Any(), orgdb.GetOrganizationByIDParams{ID: "org-1"}).
			Return(nil, nil)
		// act
		out, err := s.sut.GetOrganizationByID(ctx, "org-1")
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return organization on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		row := &orgdb.Organization{ID: "org-1", Code: "ORG001", Name: "Acme", CreatedAt: now, Version: 3}
		s.mockQ.EXPECT().GetOrganizationByID(ctx, gomock.Any(), orgdb.GetOrganizationByIDParams{ID: "org-1"}).
			Return(row, nil)
		// act
		out, err := s.sut.GetOrganizationByID(ctx, "org-1")
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "org-1", out.ID)
		assert.Equal(t, "ORG001", out.Code)
		assert.Equal(t, "Acme", out.Name)
		assert.Equal(t, int32(3), out.Version)
	})
}

func TestOrgRepo_InsertOrganization(t *testing.T) {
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
		out, err := s.sut.InsertOrganization(ctx, &domain.Organization{ID: "org-1", Code: "ORG001", Name: "Acme"})
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return duplicate error on unique violation", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().SaveOrganization(ctx, gomock.Any(), gomock.Any()).
			Return(nil, &pgconn.PgError{Code: "23505"})
		// act
		out, err := s.sut.InsertOrganization(ctx, &domain.Organization{ID: "org-1", Code: "ORG001", Name: "Acme"})
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsDuplicateError(err))
	})

	t.Run("return organization on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		row := &orgdb.Organization{ID: "org-1", Code: "ORG001", Name: "Acme", CreatedAt: now}
		s.mockQ.EXPECT().SaveOrganization(ctx, gomock.Any(), gomock.Any()).Return(row, nil)
		// act
		out, err := s.sut.InsertOrganization(ctx, &domain.Organization{ID: "org-1", Code: "ORG001", Name: "Acme"})
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "org-1", out.ID)
		assert.Equal(t, "ORG001", out.Code)
	})
}

func TestOrgRepo_GetOrgRoleByID(t *testing.T) {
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
		s.mockQ.EXPECT().GetOrgRoleByID(ctx, gomock.Any(), orgdb.GetOrgRoleByIDParams{ID: "role-1"}).
			Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.GetOrgRoleByID(ctx, "role-1")
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return not found when row is nil", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetOrgRoleByID(ctx, gomock.Any(), orgdb.GetOrgRoleByIDParams{ID: "role-1"}).
			Return(nil, nil)
		// act
		out, err := s.sut.GetOrgRoleByID(ctx, "role-1")
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return org role on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		row := &orgdb.Role{ID: "role-1", Name: "Manager", AppID: val.PtrStr("app-org"), CreatedAt: now}
		s.mockQ.EXPECT().GetOrgRoleByID(ctx, gomock.Any(), orgdb.GetOrgRoleByIDParams{ID: "role-1"}).
			Return(row, nil)
		// act
		out, err := s.sut.GetOrgRoleByID(ctx, "role-1")
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "role-1", out.ID)
		assert.Equal(t, "Manager", out.Name)
	})
}

func TestOrgRepo_InsertOrgRole(t *testing.T) {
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
		out, err := s.sut.InsertOrgRole(ctx, &domain.OrgRole{ID: "role-1", Name: "Manager", AppID: "app-org"})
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
		out, err := s.sut.InsertOrgRole(ctx, &domain.OrgRole{ID: "role-1", Name: "Manager", AppID: "app-org"})
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsDuplicateError(err))
	})

	t.Run("return org role on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		row := &orgdb.Role{ID: "role-1", Name: "Manager", AppID: val.PtrStr("app-org"), CreatedAt: now}
		s.mockQ.EXPECT().SaveOrgRole(ctx, gomock.Any(), gomock.Any()).Return(row, nil)
		// act
		out, err := s.sut.InsertOrgRole(ctx, &domain.OrgRole{ID: "role-1", Name: "Manager", AppID: "app-org"})
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "role-1", out.ID)
		assert.Equal(t, "Manager", out.Name)
	})
}

func TestOrgRepo_GetOrgMemberByID(t *testing.T) {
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
		s.mockQ.EXPECT().GetOrgMemberByIDOnly(ctx, gomock.Any(), orgdb.GetOrgMemberByIDOnlyParams{ID: "mem-1"}).
			Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.GetOrgMemberByID(ctx, "mem-1")
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return not found when row is nil", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetOrgMemberByIDOnly(ctx, gomock.Any(), orgdb.GetOrgMemberByIDOnlyParams{ID: "mem-1"}).
			Return(nil, nil)
		// act
		out, err := s.sut.GetOrgMemberByID(ctx, "mem-1")
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return org member on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		row := &orgdb.OrgMember{ID: "mem-1", OrgID: "org-1", UserID: "user-1", CreatedAt: now}
		s.mockQ.EXPECT().GetOrgMemberByIDOnly(ctx, gomock.Any(), orgdb.GetOrgMemberByIDOnlyParams{ID: "mem-1"}).
			Return(row, nil)
		s.mockQ.EXPECT().ListRoleIDsByMember(ctx, gomock.Any(), orgdb.ListRoleIDsByMemberParams{OrgMemberID: "mem-1"}).
			Return([]string{"role-1"}, nil)
		// act
		out, err := s.sut.GetOrgMemberByID(ctx, "mem-1")
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "mem-1", out.ID)
		assert.Equal(t, "org-1", out.OrgID)
		assert.Equal(t, "user-1", out.UserID)
		assert.Equal(t, []string{"role-1"}, out.RoleIDs)
	})
}

func TestOrgRepo_InsertOrgMember(t *testing.T) {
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
		txCtx := transaction.SetTx(ctx, mock_db.NewMockDBTX(ctrl))
		s.mockQ.EXPECT().SaveOrgMember(txCtx, gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.InsertOrgMember(txCtx, &domain.OrgMember{ID: "mem-1", OrgID: "org-1", UserID: "user-1", RoleIDs: []string{"role-1"}})
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return duplicate error on unique violation", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		txCtx := transaction.SetTx(ctx, mock_db.NewMockDBTX(ctrl))
		s.mockQ.EXPECT().SaveOrgMember(txCtx, gomock.Any(), gomock.Any()).
			Return(nil, &pgconn.PgError{Code: "23505"})
		// act
		out, err := s.sut.InsertOrgMember(txCtx, &domain.OrgMember{ID: "mem-1", OrgID: "org-1", UserID: "user-1", RoleIDs: []string{"role-1"}})
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsDuplicateError(err))
	})

	t.Run("return org member with role ids on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		txCtx := transaction.SetTx(ctx, mock_db.NewMockDBTX(ctrl))
		now := time.Now()
		row := &orgdb.OrgMember{ID: "mem-1", OrgID: "org-1", UserID: "user-1", CreatedAt: now}
		s.mockQ.EXPECT().SaveOrgMember(txCtx, gomock.Any(), gomock.Any()).Return(row, nil)
		s.mockQ.EXPECT().SoftDeleteOrgMemberRolesByMember(txCtx, gomock.Any(), gomock.Any()).Return(nil)
		s.mockQ.EXPECT().InsertOrgMemberRole(txCtx, gomock.Any(), gomock.Any()).
			Do(func(_ context.Context, _ any, arg orgdb.InsertOrgMemberRoleParams) {
				assert.Equal(t, "mem-1", arg.OrgMemberID)
				assert.Equal(t, "role-1", arg.RoleID)
				assert.NotEmpty(t, arg.ID)
			}).
			Return(nil)
		// act
		out, err := s.sut.InsertOrgMember(txCtx, &domain.OrgMember{ID: "mem-1", OrgID: "org-1", UserID: "user-1", RoleIDs: []string{"role-1"}})
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "mem-1", out.ID)
		assert.Equal(t, "org-1", out.OrgID)
		assert.Equal(t, []string{"role-1"}, out.RoleIDs)
	})
}
