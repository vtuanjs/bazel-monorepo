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
