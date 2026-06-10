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

func TestCommand_Delete(t *testing.T) {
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

	t.Run("return error when role not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRoles.EXPECT().GetRoleByIDForCmd(ctx, "r1").Return(nil, errs.NewNotFoundError("ROLE_NOT_FOUND", "role not found", nil))
		// act
		err := s.sut.Delete(ctx, "r1")
		// assert
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return error when delete fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)

		// arrange
		s.mockRoles.EXPECT().GetRoleByIDForCmd(ctx, "r1").Return(&roledomain.Role{ID: "r1"}, nil)
		s.mockRoles.EXPECT().SaveRole(ctx, gomock.Any()).
			Do(func(_ context.Context, r *roledomain.Role) {
				assert.Equal(t, "r1", r.ID)
				assert.NotNil(t, r.DeletedAt)
			}).
			Return(nil, errors.New("db error"))
		// act
		err := s.sut.Delete(ctx, "r1")
		// assert
		assert.Error(t, err)
	})

	t.Run("return nil when delete succeeds", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRoles.EXPECT().GetRoleByIDForCmd(ctx, "r1").Return(&roledomain.Role{ID: "r1"}, nil)
		s.mockRoles.EXPECT().SaveRole(ctx, gomock.Any()).
			Do(func(_ context.Context, r *roledomain.Role) {
				assert.Equal(t, "r1", r.ID)
				assert.NotNil(t, r.DeletedAt)
			}).
			Return(&roledomain.Role{ID: "r1"}, nil)
		// act
		err := s.sut.Delete(ctx, "r1")
		// assert
		assert.Nil(t, err)
	})
}
