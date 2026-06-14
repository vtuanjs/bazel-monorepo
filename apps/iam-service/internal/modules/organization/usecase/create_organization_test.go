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

func TestCommand_CreateOrganization(t *testing.T) {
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

	t.Run("return error when repo fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.CreateOrganizationInput{Code: "ORG001", Name: "Org"}
		s.mockRepo.EXPECT().InsertOrganization(ctx, gomock.Any()).
			Do(func(_ context.Context, org *domain.Organization) {
				assert.Equal(t, "ORG001", org.Code)
				assert.Equal(t, "Org", org.Name)
				assert.Equal(t, "actor-1", *org.CreatedByID)
				assert.NotEmpty(t, org.ID)
			}).
			Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.CreateOrganization(ctx, in)
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return organization when created successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.CreateOrganizationInput{Code: "ORG001", Name: "Org"}
		expected := &domain.Organization{ID: "org-1", Name: "Org"}
		s.mockRepo.EXPECT().InsertOrganization(ctx, gomock.Any()).
			Do(func(_ context.Context, org *domain.Organization) {
				assert.Equal(t, "ORG001", org.Code)
				assert.Equal(t, "actor-1", *org.CreatedByID)
			}).
			Return(expected, nil)
		// act
		out, err := s.sut.CreateOrganization(ctx, in)
		// assert
		assert.Nil(t, err)
		assert.Equal(t, expected, out)
	})
}
