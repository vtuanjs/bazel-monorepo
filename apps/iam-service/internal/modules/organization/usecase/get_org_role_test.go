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

func TestQuery_GetOrgRole(t *testing.T) {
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

	t.Run("return error when role not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockRepo.EXPECT().GetOrgRoleByID(ctx, "org-1", "role-1").Return(nil, domain.ErrOrgRoleNotFound)
		// act
		out, err := s.sut.GetOrgRole(ctx, "org-1", "role-1")
		// assert
		assert.Nil(t, out)
		assert.ErrorIs(t, err, domain.ErrOrgRoleNotFound)
	})

	t.Run("return role when found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		expected := &domain.OrgRole{ID: "role-1", OrgID: "org-1", Name: "Admin"}
		s.mockRepo.EXPECT().GetOrgRoleByID(ctx, "org-1", "role-1").Return(expected, nil)
		// act
		out, err := s.sut.GetOrgRole(ctx, "org-1", "role-1")
		// assert
		assert.Nil(t, err)
		assert.Equal(t, expected, out)
	})
}
