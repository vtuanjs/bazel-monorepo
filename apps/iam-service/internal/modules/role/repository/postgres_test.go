package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain"
	roledb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/repository/db"
	mock_role_repo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/repository/mock"
	mockdatabase "github.com/vtuanjsorg/monorepo/libs/go/database/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestRoleRepo_GetRoleByID(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *roleRepo
		mockQ *mock_role_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		q := mock_role_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &roleRepo{db: nil, q: q}, mockQ: q}
	}

	t.Run("return error when querier fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetRoleByID(ctx, gomock.Any(), roledb.GetRoleByIDParams{ID: "role-1"}).
			Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.GetRoleByID(ctx, "role-1")
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return not found when row is nil", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetRoleByID(ctx, gomock.Any(), roledb.GetRoleByIDParams{ID: "role-1"}).
			Return(nil, nil)
		// act
		out, err := s.sut.GetRoleByID(ctx, "role-1")
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return role on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		desc := "admin role"
		row := &roledb.GetRoleByIDRow{
			ID:          "role-1",
			Name:        "Admin",
			CreatedAt:   now,
			Description: &desc,
			Version:     3,
		}
		s.mockQ.EXPECT().GetRoleByID(ctx, gomock.Any(), roledb.GetRoleByIDParams{ID: "role-1"}).
			Return(row, nil)
		// act
		out, err := s.sut.GetRoleByID(ctx, "role-1")
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "role-1", out.ID)
		assert.Equal(t, "Admin", out.Name)
		assert.Equal(t, "admin role", out.Description)
		assert.Equal(t, int32(3), out.Version)
	})
}

func TestRoleRepo_InsertRole(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *roleRepo
		mockQ *mock_role_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		q := mock_role_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &roleRepo{db: nil, q: q}, mockQ: q}
	}

	t.Run("return error when querier fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().SaveRole(ctx, gomock.Any(), gomock.Any()).
			Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.InsertRole(ctx, &domain.Role{ID: "role-1", Name: "Admin", AppID: ""})
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return duplicate error on unique violation", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().SaveRole(ctx, gomock.Any(), gomock.Any()).
			Return(nil, &pgconn.PgError{Code: "23505"})
		// act
		out, err := s.sut.InsertRole(ctx, &domain.Role{ID: "role-1", Name: "Admin", AppID: ""})
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsDuplicateError(err))
	})

	t.Run("return role on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		row := &roledb.SaveRoleRow{ID: "role-1", Name: "Admin", CreatedAt: now, Version: 1}
		s.mockQ.EXPECT().SaveRole(ctx, gomock.Any(), gomock.Any()).Return(row, nil)
		// act
		out, err := s.sut.InsertRole(ctx, &domain.Role{ID: "role-1", Name: "Admin", AppID: ""})
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "role-1", out.ID)
		assert.Equal(t, "Admin", out.Name)
		assert.Equal(t, int32(1), out.Version)
	})
}

func TestRoleRepo_RetryUpdateRole(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	t.Run("read on the pool without opening a tx when RetryUpdateRole runs without a tx in ctx", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		mockQ := mock_role_repo.NewMockQuerier(ctrl)
		mockPool := mockdatabase.NewMockPool(ctrl)
		sut := &roleRepo{db: mockPool, q: mockQ}
		// arrange — no Begin: the load runs on the pool; mutateFn fails right after
		mockQ.EXPECT().GetRoleByID(gomock.Any(), mockPool, roledb.GetRoleByIDParams{ID: "role-1"}).
			Return(&roledb.GetRoleByIDRow{ID: "role-1"}, nil)
		// act
		out, err := sut.RetryUpdateRole(ctx, "role-1", func(*domain.Role) error { return errors.New("rule failed") })
		// assert
		assert.Nil(t, out)
		assert.EqualError(t, err, "rule failed")
	})
}
