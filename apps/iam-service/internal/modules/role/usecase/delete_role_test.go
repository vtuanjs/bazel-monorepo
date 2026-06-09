package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	mock_role_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain/mock"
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

	t.Run("return error when delete fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockRoles.EXPECT().Delete(ctx, "r1").Return(errors.New("db error"))
		// act
		err := s.sut.Delete(ctx, "r1")
		// assert
		assert.Error(t, err)
	})

	t.Run("return nil when delete succeeds", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockRoles.EXPECT().Delete(ctx, "r1").Return(nil)
		// act
		err := s.sut.Delete(ctx, "r1")
		// assert
		assert.Nil(t, err)
	})
}
