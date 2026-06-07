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

func TestCommand_CreateOrgRole(t *testing.T) {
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
		in := domain.CreateOrgRoleInput{OrgID: "org-1", Name: "Admin"}
		s.mockRepo.EXPECT().CreateOrgRole(ctx, in).Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.CreateOrgRole(ctx, in)
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return role when created successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.CreateOrgRoleInput{OrgID: "org-1", Name: "Admin"}
		expected := &domain.OrgRole{ID: "role-1", Name: "Admin", OrgID: "org-1"}
		s.mockRepo.EXPECT().CreateOrgRole(ctx, in).Return(expected, nil)
		// act
		out, err := s.sut.CreateOrgRole(ctx, in)
		// assert
		assert.Nil(t, err)
		assert.Equal(t, expected, out)
	})
}
