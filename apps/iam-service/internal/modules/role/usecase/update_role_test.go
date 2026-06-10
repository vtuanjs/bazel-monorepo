package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	roledomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain"
	mock_role_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"go.uber.org/mock/gomock"
)

func TestCommand_Update(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", []string{}, "")

	type testSuite struct {
		sut       *command
		mockRoles *mock_role_domain.MockRoleRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRoles := mock_role_domain.NewMockRoleRepository(ctrl)
		return &testSuite{
			sut:       &command{roles: mockRoles},
			mockRoles: mockRoles,
		}
	}

	in := roledomain.UpdateInput{ID: "r1", Name: "Editor", Description: "Editor role"}

	t.Run("return error when role not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRoles.EXPECT().GetRoleByIDForCmd(ctx, in.ID).Return(nil, errs.NewNotFoundError("ROLE_NOT_FOUND", "role not found", nil))
		// act
		out, err := s.sut.Update(ctx, in)
		// assert
		assert.True(t, errs.IsNotFoundError(err))
		assert.Nil(t, out)
	})

	t.Run("return error when save fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRoles.EXPECT().GetRoleByIDForCmd(ctx, in.ID).Return(&roledomain.Role{ID: "r1", Name: "Old", Group: "INTERNAL", Description: "old"}, nil)
		s.mockRoles.EXPECT().SaveRole(ctx, gomock.Any()).
			Do(func(_ context.Context, r *roledomain.Role) {
				assert.Equal(t, "Editor", r.Name)
				assert.Equal(t, "Editor role", r.Description)
				assert.Equal(t, "actor-1", r.UpdatedByID)
			}).
			Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.Update(ctx, in)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return error when name already exists", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRoles.EXPECT().GetRoleByIDForCmd(ctx, in.ID).Return(&roledomain.Role{ID: "r1", Name: "Old"}, nil)
		s.mockRoles.EXPECT().SaveRole(ctx, gomock.Any()).Return(nil, errs.NewDuplicateError("ROLE_NAME_ALREADY_EXISTS", "role name already exists", nil))
		// act
		out, err := s.sut.Update(ctx, in)
		// assert
		assert.True(t, errs.IsDuplicateError(err))
		assert.Nil(t, out)
	})

	t.Run("return role output when update succeeds", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRoles.EXPECT().GetRoleByIDForCmd(ctx, in.ID).Return(&roledomain.Role{ID: "r1", Name: "Old", Group: "INTERNAL", Description: "old"}, nil)
		s.mockRoles.EXPECT().SaveRole(ctx, gomock.Any()).
			Do(func(_ context.Context, r *roledomain.Role) {
				assert.Equal(t, "r1", r.ID)
				assert.Equal(t, "Editor", r.Name)
				assert.Equal(t, "Editor role", r.Description)
				assert.Equal(t, "actor-1", r.UpdatedByID)
			}).
			Return(&roledomain.Role{ID: "r1", Name: "Editor", Group: "INTERNAL", Description: "Editor role"}, nil)
		// act
		out, err := s.sut.Update(ctx, in)
		// assert
		assert.Nil(t, err)
		assert.NotNil(t, out)
		assert.Equal(t, "r1", out.ID)
		assert.Equal(t, "Editor", out.Name)
	})
}
