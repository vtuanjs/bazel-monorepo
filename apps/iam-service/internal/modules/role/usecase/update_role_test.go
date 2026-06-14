package usecase

import (
	"context"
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

	t.Run("return role output when update succeeds", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRoles.EXPECT().RetryUpdateRole(ctx, in.ID, gomock.Any()).
			DoAndReturn(func(_ context.Context, _ string, mutate func(*roledomain.Role) error) (*roledomain.Role, error) {
				r := &roledomain.Role{ID: "r1", Name: "Old", Group: "INTERNAL", Description: "old"}
				assert.NoError(t, mutate(r))
				assert.Equal(t, "Editor", r.Name)
				assert.Equal(t, "Editor role", r.Description)
				assert.Equal(t, "actor-1", r.UpdatedByID)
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
