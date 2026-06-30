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

func TestCommand_CreateOrgRole(t *testing.T) {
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
		in := domain.CreateOrgRoleInput{Name: "Admin", AppID: "app-org"}
		s.mockRepo.EXPECT().InsertOrgRole(ctx, gomock.Any()).
			Do(func(_ context.Context, role *domain.OrgRole) {
				assert.Equal(t, "Admin", role.Name)
				assert.Equal(t, "app-org", role.AppID)
				assert.Equal(t, "actor-1", *role.CreatedByID)
				assert.NotEmpty(t, role.ID)
			}).
			Return(nil, errors.New("db error"))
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
		in := domain.CreateOrgRoleInput{Name: "Admin", AppID: "app-org"}
		expected := &domain.OrgRole{ID: "role-1", Name: "Admin", AppID: "app-org"}
		s.mockRepo.EXPECT().InsertOrgRole(ctx, gomock.Any()).
			Do(func(_ context.Context, role *domain.OrgRole) {
				assert.Equal(t, "actor-1", *role.CreatedByID)
			}).
			Return(expected, nil)
		// act
		out, err := s.sut.CreateOrgRole(ctx, in)
		// assert
		assert.Nil(t, err)
		assert.Equal(t, expected, out)
	})
}
