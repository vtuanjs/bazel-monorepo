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

func TestCommand_CreateOrgMember(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", "")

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

	t.Run("return error when repo fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.CreateOrgMemberInput{OrgID: "org-1", UserID: "user-1", RoleIDs: []string{"role-1"}}
		s.mockRepo.EXPECT().InsertOrgMember(ctx, gomock.Any()).
			Do(func(_ context.Context, m *domain.OrgMember) {
				assert.Equal(t, "org-1", m.OrgID)
				assert.Equal(t, "user-1", m.UserID)
				assert.Equal(t, []string{"role-1"}, m.RoleIDs)
				assert.Equal(t, "actor-1", *m.CreatedByID)
				assert.NotEmpty(t, m.ID)
			}).
			Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.CreateOrgMember(ctx, in)
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return error when member already exists", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.CreateOrgMemberInput{OrgID: "org-1", UserID: "user-1", RoleIDs: []string{"role-1"}}
		s.mockRepo.EXPECT().InsertOrgMember(ctx, gomock.Any()).Return(nil, errs.NewDuplicateError("ORG_MEMBER_ALREADY_EXISTS", "member already belongs to this organization", nil))
		// act
		out, err := s.sut.CreateOrgMember(ctx, in)
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsDuplicateError(err))
	})

	t.Run("return member when created successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.CreateOrgMemberInput{OrgID: "org-1", UserID: "user-1", RoleIDs: []string{"role-1"}}
		expected := &domain.OrgMember{ID: "member-1", OrgID: "org-1", UserID: "user-1"}
		s.mockRepo.EXPECT().InsertOrgMember(ctx, gomock.Any()).
			Do(func(_ context.Context, m *domain.OrgMember) {
				assert.Equal(t, "actor-1", *m.CreatedByID)
			}).
			Return(expected, nil)
		// act
		out, err := s.sut.CreateOrgMember(ctx, in)
		// assert
		assert.Nil(t, err)
		assert.Equal(t, expected, out)
	})
}
