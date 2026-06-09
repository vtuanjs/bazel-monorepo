package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	roledomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain"
	mock_role_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"go.uber.org/mock/gomock"
)

func TestCommand_Create(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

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

	in := roledomain.CreateInput{Name: "Admin", Group: "INTERNAL", Description: "Admin role"}

	t.Run("return error when save fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockRoles.EXPECT().Save(ctx, gomock.Any()).Return(errors.New("db error"))
		// act
		out, err := s.sut.Create(ctx, in)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return error when name already exists", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockRoles.EXPECT().Save(ctx, gomock.Any()).Return(errs.NewDuplicateError("role.name_already_exists", "role name already exists", nil))
		// act
		out, err := s.sut.Create(ctx, in)
		// assert
		assert.True(t, errs.IsDuplicateError(err))
		assert.Nil(t, out)
	})

	t.Run("return role output when create succeeds", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockRoles.EXPECT().Save(ctx, gomock.Any()).Return(nil)
		// act
		out, err := s.sut.Create(ctx, in)
		// assert
		assert.Nil(t, err)
		assert.NotNil(t, out)
		assert.NotEmpty(t, out.ID)
		assert.Equal(t, "Admin", out.Name)
	})
}
