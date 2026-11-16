package transport

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain"
	mock_role_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain/mock"
	roledb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/repository/db"
	mock_role_repo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/repository/mock"
	"github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/usecase"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
	iamv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/iam/v1"
)

// The handler runs on the real usecases; only the repository and querier are
// mocked. ctx carries a stub tx so query reads resolve a DB without a pool.

type testSuite struct {
	sut       *Handler
	mockRoles *mock_role_domain.MockRoleRepository
	mockQ     *mock_role_repo.MockQuerier
}

func newSuite(ctrl *gomock.Controller) *testSuite {
	roles := mock_role_domain.NewMockRoleRepository(ctrl)
	q := mock_role_repo.NewMockQuerier(ctrl)
	h := NewHandler(usecase.NewCommand(roles), usecase.NewQuery(nil, q))
	return &testSuite{sut: h, mockRoles: roles, mockQ: q}
}

func newCtx(t *testing.T) context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	t.Cleanup(cancel)
	return testutil.StubTxCtx(ctx)
}

func TestRoleHandler_CreateRole(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.CreateRoleRequest{Name: "Admin", Description: "admin role"})

	t.Run("return already exists when name is taken", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRoles.EXPECT().InsertRole(gomock.Any(), gomock.Any()).
			Return(nil, errs.NewDuplicateError("ROLE_NAME_ALREADY_EXISTS", "role name already exists", nil))
		// act
		resp, err := s.sut.CreateRole(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeAlreadyExists, connect.CodeOf(err))
	})

	t.Run("return role on success", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRoles.EXPECT().InsertRole(gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ context.Context, r *domain.Role) (*domain.Role, error) {
				assert.Equal(t, "Admin", r.Name)
				assert.Equal(t, "admin role", r.Description)
				saved := *r
				saved.ID = "role-1"
				return &saved, nil
			})
		// act
		resp, err := s.sut.CreateRole(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "role-1", resp.Msg.Role.Id)
		assert.Equal(t, "Admin", resp.Msg.Role.Name)
		assert.Equal(t, "admin role", resp.Msg.Role.Description)
	})
}

func TestRoleHandler_ListRoles(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.ListRolesRequest{})

	t.Run("return internal error when query fails", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().ListRoles(gomock.Any(), gomock.Any()).
			Return(nil, errs.NewInternalError("DB_ERROR", "db error", nil))
		// act
		resp, err := s.sut.ListRoles(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeInternal, connect.CodeOf(err))
	})

	t.Run("return roles on success", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		appID := "INTERNAL"
		s.mockQ.EXPECT().ListRoles(gomock.Any(), gomock.Any()).Return([]roledb.ListRolesRow{
			{ID: "role-1", Name: "Admin", AppID: &appID},
			{ID: "role-2", Name: "Viewer"},
		}, nil)
		// act
		resp, err := s.sut.ListRoles(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Len(t, resp.Msg.Roles, 2)
		assert.Equal(t, "role-1", resp.Msg.Roles[0].Id)
		assert.Equal(t, "INTERNAL", resp.Msg.Roles[0].AppId)
		assert.Equal(t, "Viewer", resp.Msg.Roles[1].Name)
	})
}

func TestRoleHandler_GetRole(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.GetRoleRequest{Id: "role-1"})

	t.Run("return not found when role does not exist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().GetRoleByID(gomock.Any(), gomock.Any(), roledb.GetRoleByIDParams{ID: "role-1"}).Return(nil, nil)
		// act
		resp, err := s.sut.GetRole(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	})

	t.Run("return role on success", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().GetRoleByID(gomock.Any(), gomock.Any(), roledb.GetRoleByIDParams{ID: "role-1"}).
			Return(&roledb.GetRoleByIDRow{ID: "role-1", Name: "Admin"}, nil)
		// act
		resp, err := s.sut.GetRole(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "role-1", resp.Msg.Role.Id)
		assert.Equal(t, "Admin", resp.Msg.Role.Name)
	})
}

func TestRoleHandler_DeleteRole(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.DeleteRoleRequest{Id: "role-1"})

	t.Run("return not found when role does not exist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRoles.EXPECT().RetryUpdateRole(gomock.Any(), "role-1", gomock.Any()).
			Return(nil, errs.NewNotFoundError("ROLE_NOT_FOUND", "role not found", nil))
		// act
		resp, err := s.sut.DeleteRole(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	})

	t.Run("return ok on success", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRoles.EXPECT().RetryUpdateRole(gomock.Any(), "role-1", gomock.Any()).
			DoAndReturn(func(_ context.Context, _ string, fn func(*domain.Role) error) (*domain.Role, error) {
				r := &domain.Role{ID: "role-1"}
				return r, fn(r)
			})
		// act
		resp, err := s.sut.DeleteRole(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.NotNil(t, resp)
	})
}
