package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	mock_org_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain/mock"
	"go.uber.org/mock/gomock"
)

func TestCommand_CreateOrgMember(t *testing.T) {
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
		in := domain.CreateOrgMemberInput{OrgID: "org-1", UserID: "user-1", RoleID: "role-1"}
		s.mockRepo.EXPECT().CreateOrgMember(ctx, in).Return(nil, domain.ErrOrgMemberAlreadyExists)
		// act
		out, err := s.sut.CreateOrgMember(ctx, in)
		// assert
		assert.Nil(t, out)
		assert.ErrorIs(t, err, domain.ErrOrgMemberAlreadyExists)
	})

	t.Run("return member when created successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.CreateOrgMemberInput{OrgID: "org-1", UserID: "user-1", RoleID: "role-1"}
		expected := &domain.OrgMember{ID: "member-1", OrgID: "org-1", UserID: "user-1"}
		s.mockRepo.EXPECT().CreateOrgMember(ctx, in).Return(expected, nil)
		// act
		out, err := s.sut.CreateOrgMember(ctx, in)
		// assert
		assert.Nil(t, err)
		assert.Equal(t, expected, out)
	})
}
