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
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"go.uber.org/mock/gomock"
)

func TestCommand_DeleteOrgRole(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "user-1", "jti", []string{}, false)

	type testSuite struct {
		sut      *Command
		mockRepo *mock_org_domain.MockOrgRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_org_domain.NewMockOrgRepository(ctrl)
		return &testSuite{
			sut:      NewCommand(mockRepo),
			mockRepo: mockRepo,
		}
	}

	t.Run("return error when GetOrgRoleByIDForWrite fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockRepo.EXPECT().GetOrgRoleByIDForWrite(ctx, "org-1", "role-1").Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.DeleteOrgRole(ctx, "org-1", "role-1")
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return error when role is a system role", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		systemRole := &domain.OrgRole{ID: "role-1", OrgID: "org-1", IsSystem: true}
		s.mockRepo.EXPECT().GetOrgRoleByIDForWrite(ctx, "org-1", "role-1").Return(systemRole, nil)
		// act
		out, err := s.sut.DeleteOrgRole(ctx, "org-1", "role-1")
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsConflictError(err))
	})

	t.Run("return error when SoftDeleteOrgRole fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		role := &domain.OrgRole{ID: "role-1", OrgID: "org-1", IsSystem: false}
		s.mockRepo.EXPECT().GetOrgRoleByIDForWrite(ctx, "org-1", "role-1").Return(role, nil)
		s.mockRepo.EXPECT().SoftDeleteOrgRole(ctx, "org-1", "role-1", "user-1").Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.DeleteOrgRole(ctx, "org-1", "role-1")
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return role when deleted successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		role := &domain.OrgRole{ID: "role-1", OrgID: "org-1", IsSystem: false}
		s.mockRepo.EXPECT().GetOrgRoleByIDForWrite(ctx, "org-1", "role-1").Return(role, nil)
		s.mockRepo.EXPECT().SoftDeleteOrgRole(ctx, "org-1", "role-1", "user-1").Return(role, nil)
		// act
		out, err := s.sut.DeleteOrgRole(ctx, "org-1", "role-1")
		// assert
		assert.Nil(t, err)
		assert.Equal(t, role, out)
	})
}
