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

func TestCommand_UpdateOrgMember(t *testing.T) {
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

	t.Run("return error when member not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.UpdateOrgMemberInput{OrgID: "org-1", MemberID: "member-1", RoleID: "role-2"}
		s.mockRepo.EXPECT().GetOrgMemberByIDForWrite(ctx, "org-1", "member-1").Return(nil, errors.New("not found"))
		// act
		out, err := s.sut.UpdateOrgMember(ctx, in)
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return error when update fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.UpdateOrgMemberInput{OrgID: "org-1", MemberID: "member-1", RoleID: "role-2"}
		s.mockRepo.EXPECT().GetOrgMemberByIDForWrite(ctx, "org-1", "member-1").Return(&domain.OrgMember{ID: "member-1"}, nil)
		s.mockRepo.EXPECT().UpdateOrgMember(ctx, domain.UpdateOrgMemberInput{OrgID: "org-1", MemberID: "member-1", RoleID: "role-2", UpdatedByID: "actor-1"}).Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.UpdateOrgMember(ctx, in)
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return member when updated successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.UpdateOrgMemberInput{OrgID: "org-1", MemberID: "member-1", RoleID: "role-2"}
		expected := &domain.OrgMember{ID: "member-1", OrgID: "org-1", RoleID: "role-2"}
		s.mockRepo.EXPECT().GetOrgMemberByIDForWrite(ctx, "org-1", "member-1").Return(&domain.OrgMember{ID: "member-1"}, nil)
		s.mockRepo.EXPECT().UpdateOrgMember(ctx, domain.UpdateOrgMemberInput{OrgID: "org-1", MemberID: "member-1", RoleID: "role-2", UpdatedByID: "actor-1"}).Return(expected, nil)
		// act
		out, err := s.sut.UpdateOrgMember(ctx, in)
		// assert
		assert.Nil(t, err)
		assert.Equal(t, expected, out)
	})
}
