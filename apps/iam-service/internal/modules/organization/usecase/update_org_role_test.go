package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	mock_org_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"go.uber.org/mock/gomock"
)

func TestCommand_UpdateOrgRole(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", []string{}, "")

	type testSuite struct {
		sut      *command
		mockRepo *mock_org_domain.MockOrgRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_org_domain.NewMockOrgRepository(ctrl)
		return &testSuite{
			sut:      &command{repo: mockRepo},
			mockRepo: mockRepo,
		}
	}

	t.Run("return error when role not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.UpdateOrgRoleInput{RoleID: "role-1", Name: "Updated"}
		s.mockRepo.EXPECT().RetryUpdateOrgRole(ctx, "role-1", gomock.Any()).Return(nil, errors.New("not found"))
		// act
		out, err := s.sut.UpdateOrgRole(ctx, in)
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return error when update fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.UpdateOrgRoleInput{RoleID: "role-1", Name: "Updated"}
		s.mockRepo.EXPECT().RetryUpdateOrgRole(ctx, "role-1", gomock.Any()).
			DoAndReturn(func(_ context.Context, _ string, mutateFn func(*domain.OrgRole) error) (*domain.OrgRole, error) {
				role := &domain.OrgRole{ID: "role-1"}
				assert.NoError(t, mutateFn(role))
				assert.Equal(t, "Updated", role.Name)
				assert.Equal(t, "actor-1", *role.UpdatedByID)
				return nil, errors.New("db error")
			})
		// act
		out, err := s.sut.UpdateOrgRole(ctx, in)
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return role when updated successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.UpdateOrgRoleInput{RoleID: "role-1", Name: "Updated"}
		expected := &domain.OrgRole{ID: "role-1", Name: "Updated"}
		s.mockRepo.EXPECT().RetryUpdateOrgRole(ctx, "role-1", gomock.Any()).
			DoAndReturn(func(_ context.Context, _ string, mutateFn func(*domain.OrgRole) error) (*domain.OrgRole, error) {
				role := &domain.OrgRole{ID: "role-1"}
				assert.NoError(t, mutateFn(role))
				return expected, nil
			})
		// act
		out, err := s.sut.UpdateOrgRole(ctx, in)
		// assert
		assert.Nil(t, err)
		assert.Equal(t, expected, out)
	})
}
