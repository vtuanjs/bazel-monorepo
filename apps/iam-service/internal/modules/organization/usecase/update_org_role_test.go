package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	mock_org_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain/mock"
	"go.uber.org/mock/gomock"
)

func TestCommand_UpdateOrgRole(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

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

	t.Run("return error when repo fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.UpdateOrgRoleInput{OrgID: "org-1", RoleID: "role-1", Name: "Updated"}
		s.mockRepo.EXPECT().UpdateOrgRole(ctx, in).Return(nil, errors.New("db error"))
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
		in := domain.UpdateOrgRoleInput{OrgID: "org-1", RoleID: "role-1", Name: "Updated"}
		expected := &domain.OrgRole{ID: "role-1", Name: "Updated", OrgID: "org-1"}
		s.mockRepo.EXPECT().UpdateOrgRole(ctx, in).Return(expected, nil)
		// act
		out, err := s.sut.UpdateOrgRole(ctx, in)
		// assert
		assert.Nil(t, err)
		assert.Equal(t, expected, out)
	})
}
