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

func TestQuery_ListOrgMembers(t *testing.T) {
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

	t.Run("return error when repo fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.ListOrgMembersInput{OrgID: "org-1", Skip: 0, Limit: 10}
		s.mockRepo.EXPECT().ListOrgMembers(ctx, in).Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.ListOrgMembers(ctx, in)
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return list when fetched successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.ListOrgMembersInput{OrgID: "org-1", Skip: 0, Limit: 10}
		expected := &domain.ListOrgMembersResult{
			Items: []domain.OrgMember{{ID: "member-1", OrgID: "org-1"}},
			Total: 1,
		}
		s.mockRepo.EXPECT().ListOrgMembers(ctx, in).Return(expected, nil)
		// act
		out, err := s.sut.ListOrgMembers(ctx, in)
		// assert
		assert.Nil(t, err)
		assert.Equal(t, expected, out)
	})
}
