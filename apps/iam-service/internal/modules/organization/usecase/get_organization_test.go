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

func TestQuery_GetOrganization(t *testing.T) {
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

	t.Run("return error when organization not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockRepo.EXPECT().GetOrganizationByID(ctx, "org-1").Return(nil, domain.ErrOrganizationNotFound)
		// act
		out, err := s.sut.GetOrganization(ctx, "org-1")
		// assert
		assert.Nil(t, out)
		assert.ErrorIs(t, err, domain.ErrOrganizationNotFound)
	})

	t.Run("return organization when found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		expected := &domain.Organization{ID: "org-1", Name: "Test"}
		s.mockRepo.EXPECT().GetOrganizationByID(ctx, "org-1").Return(expected, nil)
		// act
		out, err := s.sut.GetOrganization(ctx, "org-1")
		// assert
		assert.Nil(t, err)
		assert.Equal(t, expected, out)
	})
}
