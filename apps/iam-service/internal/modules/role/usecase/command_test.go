package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	roledomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain"
	mock_role_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestCommand_Create(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut       *Command
		mockRoles *mock_role_domain.MockRoleRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRoles := mock_role_domain.NewMockRoleRepository(ctrl)
		return &testSuite{
			sut:       &Command{roles: mockRoles},
			mockRoles: mockRoles,
		}
	}

	in := roledomain.CreateInput{Name: "Admin", AppID: "INTERNAL", Description: "Admin role"}

	t.Run("return error when save fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRoles.EXPECT().InsertRole(ctx, gomock.Any()).Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.Create(ctx, in)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return error when name already exists", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRoles.EXPECT().InsertRole(ctx, gomock.Any()).Return(nil, errs.NewDuplicateError("ROLE_NAME_ALREADY_EXISTS", "role name already exists", nil))
		// act
		out, err := s.sut.Create(ctx, in)
		// assert
		assert.True(t, errs.IsDuplicateError(err))
		assert.Nil(t, out)
	})

	t.Run("return role output when create succeeds", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		saved := &roledomain.Role{ID: "role-1", Name: "Admin", AppID: "INTERNAL", Description: "Admin role"}
		s.mockRoles.EXPECT().InsertRole(ctx, gomock.Any()).Return(saved, nil)
		// act
		out, err := s.sut.Create(ctx, in)
		// assert
		assert.Nil(t, err)
		assert.NotNil(t, out)
		assert.Equal(t, "role-1", out.ID)
		assert.Equal(t, "Admin", out.Name)
	})
}

func TestCommand_Update(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", "")

	type testSuite struct {
		sut       *Command
		mockRoles *mock_role_domain.MockRoleRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRoles := mock_role_domain.NewMockRoleRepository(ctrl)
		return &testSuite{
			sut:       &Command{roles: mockRoles},
			mockRoles: mockRoles,
		}
	}

	in := roledomain.UpdateInput{ID: "r1", Name: "Editor", Description: "Editor role"}

	t.Run("return role output when update succeeds", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRoles.EXPECT().RetryUpdateRole(ctx, in.ID, gomock.Any()).
			DoAndReturn(func(_ context.Context, _ string, mutate func(*roledomain.Role) error) (*roledomain.Role, error) {
				r := &roledomain.Role{ID: "r1", Name: "Old", AppID: "INTERNAL", Description: "old"}
				assert.NoError(t, mutate(r))
				assert.Equal(t, "Editor", r.Name)
				assert.Equal(t, "Editor role", r.Description)
				assert.Equal(t, "actor-1", r.UpdatedByID)
				assert.WithinDuration(t, time.Now(), r.UpdatedAt, time.Second)
				return r, nil
			})
		// act
		out, err := s.sut.Update(ctx, in)
		// assert
		assert.Nil(t, err)
		assert.NotNil(t, out)
		assert.Equal(t, "r1", out.ID)
		assert.Equal(t, "Editor", out.Name)
	})

	t.Run("return nil output and error when update fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRoles.EXPECT().RetryUpdateRole(ctx, in.ID, gomock.Any()).
			Return(nil, errs.NewNotFoundError("ROLE_NOT_FOUND", "role not found", nil))
		// act
		out, err := s.sut.Update(ctx, in)
		// assert
		assert.True(t, errs.IsNotFoundError(err))
		assert.Nil(t, out)
	})
}

func TestCommand_Delete(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut       *Command
		mockRoles *mock_role_domain.MockRoleRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRoles := mock_role_domain.NewMockRoleRepository(ctrl)
		return &testSuite{
			sut:       &Command{roles: mockRoles},
			mockRoles: mockRoles,
		}
	}

	t.Run("return error when role not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRoles.EXPECT().RetryUpdateRole(ctx, "r1", gomock.Any()).Return(nil, errs.NewNotFoundError("ROLE_NOT_FOUND", "role not found", nil))
		// act
		err := s.sut.Delete(ctx, "r1")
		// assert
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return error when delete fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)

		// arrange
		s.mockRoles.EXPECT().RetryUpdateRole(ctx, "r1", gomock.Any()).
			DoAndReturn(func(_ context.Context, _ string, mutate func(*roledomain.Role) error) (*roledomain.Role, error) {
				r := &roledomain.Role{ID: "r1"}
				assert.NoError(t, mutate(r))
				assert.NotNil(t, r.DeletedAt)
				return nil, errors.New("db error")
			})
		// act
		err := s.sut.Delete(ctx, "r1")
		// assert
		assert.Error(t, err)
	})

	t.Run("return nil when delete succeeds", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRoles.EXPECT().RetryUpdateRole(ctx, "r1", gomock.Any()).
			DoAndReturn(func(_ context.Context, _ string, mutate func(*roledomain.Role) error) (*roledomain.Role, error) {
				r := &roledomain.Role{ID: "r1"}
				assert.NoError(t, mutate(r))
				assert.Equal(t, "r1", r.ID)
				assert.NotNil(t, r.DeletedAt)
				return r, nil
			})
		// act
		err := s.sut.Delete(ctx, "r1")
		// assert
		assert.Nil(t, err)
	})
}
