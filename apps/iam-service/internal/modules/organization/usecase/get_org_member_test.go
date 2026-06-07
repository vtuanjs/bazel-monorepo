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

func TestQuery_GetOrgMember(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut      *Query
		mockRepo *mock_org_domain.MockOrgRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_org_domain.NewMockOrgRepository(ctrl)
		return &testSuite{
			sut:      NewQuery(mockRepo),
			mockRepo: mockRepo,
		}
	}

	t.Run("return error when member not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockRepo.EXPECT().GetOrgMemberByID(ctx, "org-1", "member-1").Return(nil, domain.ErrOrgMemberNotFound)
		// act
		out, err := s.sut.GetOrgMember(ctx, "org-1", "member-1")
		// assert
		assert.Nil(t, out)
		assert.ErrorIs(t, err, domain.ErrOrgMemberNotFound)
	})

	t.Run("return member when found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		expected := &domain.OrgMember{ID: "member-1", OrgID: "org-1", UserID: "user-1"}
		s.mockRepo.EXPECT().GetOrgMemberByID(ctx, "org-1", "member-1").Return(expected, nil)
		// act
		out, err := s.sut.GetOrgMember(ctx, "org-1", "member-1")
		// assert
		assert.Nil(t, err)
		assert.Equal(t, expected, out)
	})
}
